# Migrating from the bundled MinIO

Older TuneSlap compose files ran MinIO. The MinIO community edition is no longer
maintained and gets no security fixes, so plan to move your files to other
S3-compatible storage. This guide upgrades TuneSlap first, keeping MinIO and its
data in place, and moves the files afterwards. Each stage can be done on its own.

Commands below use `docker-compose.deploy.yml`. Replace `example.com` names with
yours, and `PROJECT` with your Compose project name (`docker compose ls`).

## Do this now: close anonymous write access

The old `createbuckets` service ran `mc anonymous set public`, which lets anyone
on the internet upload, overwrite, delete and list your files. Fix it before
anything else, without waiting for an upgrade.

Set an `mc` alias for your server, then allow anonymous reads of single objects
and nothing else:

```bash
mc alias set tuneslap https://media.example.com "$S3_ACCESS_KEY" "$S3_SECRET_KEY"

for bucket in tuneslap-media tuneslap-uploads; do
  cat > "$bucket-policy.json" <<JSON
{"Version":"2012-10-17","Statement":[{"Effect":"Allow","Principal":{"AWS":["*"]},"Action":["s3:GetObject"],"Resource":["arn:aws:s3:::$bucket/*"]}]}
JSON
  mc anonymous set-json "$bucket-policy.json" "tuneslap/$bucket"
done

mc anonymous set none tuneslap/tuneslap-user-uploads-staging
```

The old compose file sets the buckets back to public every time it is deployed,
so do not redeploy it after this. Look through the buckets for files you do not
recognise. If your server used the `minioadmin` default keys, change them in the
same maintenance window: they are public knowledge.

The uploads bucket keeps anonymous read for now, because existing records point
straight at it. You remove that in stage 2.

## Before you start

1. Back up the database:

   ```bash
   docker compose -f docker-compose.deploy.yml exec -T mongodb \
     mongodump --archive --gzip > mongo-before-upgrade.archive.gz
   ```

2. Back up the files while MinIO is stopped:

   ```bash
   docker compose -f docker-compose.deploy.yml stop minio
   docker run --rm -v PROJECT_minio_data:/data:ro -v "$PWD":/backup alpine \
     tar czf /backup/minio-before-upgrade.tar.gz -C /data .
   docker compose -f docker-compose.deploy.yml start minio
   ```

3. Note the MinIO image you are running. New MinIO images are no longer
   published, so keep the one you have:

   ```bash
   docker inspect --format '{{.Image}}' PROJECT-minio-1
   docker image inspect --format '{{index .RepoDigests 0}}' minio/minio:latest
   ```

4. Note the TuneSlap image versions you are running, for rollback.

Never run `docker compose down -v` and never prune volumes during any of this.
`PROJECT_minio_data` is the only copy of your files until stage 3 is verified.

## Stage 1: upgrade TuneSlap, keep MinIO

The new compose file has no default secrets and will not deploy until these are
set in the stack's environment:

```bash
# Keeps the MinIO service and its volume running
COMPOSE_PROFILES=legacy-minio
S3_ENDPOINT=http://minio:9000
S3_EXTERNAL_ENDPOINT=https://media.example.com
S3_ACCESS_KEY=          # becomes the MinIO root user
S3_SECRET_KEY=          # becomes the MinIO root password
JWT_SECRET=             # changing it signs everyone out
# LEGACY_MINIO_IMAGE=minio/minio@sha256:...   # the digest you noted
```

Set these too. Their old defaults changed:

```bash
# The old default was true. True deletes all accounts but the demo user hourly,
# so set it only on a public demo.
DEMO_MODE=false
# The browser origins allowed to call your API
CORS_ALLOWED_ORIGINS=https://app.example.com
API_URL=https://api.example.com/api/v1
```

Add `docs` to `COMPOSE_PROFILES` if you serve the API explorer:
`COMPOSE_PROFILES=legacy-minio,docs`.

`legacy-minio` is essential. Without it Compose does not manage MinIO at all. A
container that is already running is left as it was, with its old keys, and a
fresh host never starts one.

Do not change the project name. It prefixes the volume names, and a new name
starts you on empty volumes.

The compose file also stops publishing MongoDB and Redis to the network. If
something outside the host connects to them, set `MONGODB_BIND` or `REDIS_BIND`.

Deploy, then check:

```bash
docker compose -f docker-compose.deploy.yml ps
docker inspect --format '{{range .Mounts}}{{.Name}}{{end}}' PROJECT-minio-1   # PROJECT_minio_data
```

Sign in, play an existing sound, upload a new one, process it and play it.

## Stage 2: store keys, make uploads private

```bash
# Dry run: shows what would change, and which other hosts appear in your data
docker compose -f docker-compose.deploy.yml run --rm server ./main migrate-storage-urls

# Write
docker compose -f docker-compose.deploy.yml run --rm server ./main migrate-storage-urls --apply
```

If the dry run lists an old address of your own storage as left unchanged, add
`--from https://old-address`. Addresses on other hosts, such as stock images,
are meant to stay.

Check that existing boards and the library still load, then remove anonymous
access from the uploads bucket. TuneSlap now signs those links:

```bash
mc anonymous set none tuneslap/tuneslap-uploads
```

## Stage 3: move off MinIO

1. Set up the new storage: a SeaweedFS service of its own (see the `s3` service
   in `docker-compose.selfhost.yml`) or a hosted provider. Create both buckets
   with the rules in [Object storage](SELF_HOSTING.md#object-storage). Give it a
   temporary address so MinIO keeps serving.
2. Copy the objects with [rclone](https://rclone.org), which keeps content types:

   ```bash
   export RCLONE_CONFIG_OLD_TYPE=s3 RCLONE_CONFIG_OLD_PROVIDER=Minio \
     RCLONE_CONFIG_OLD_ENDPOINT=https://media.example.com \
     RCLONE_CONFIG_OLD_ACCESS_KEY_ID=... RCLONE_CONFIG_OLD_SECRET_ACCESS_KEY=...
   export RCLONE_CONFIG_NEW_TYPE=s3 RCLONE_CONFIG_NEW_PROVIDER=Other \
     RCLONE_CONFIG_NEW_ENDPOINT=https://new-s3.example.com \
     RCLONE_CONFIG_NEW_ACCESS_KEY_ID=... RCLONE_CONFIG_NEW_SECRET_ACCESS_KEY=...

   for bucket in tuneslap-media tuneslap-uploads; do
     rclone sync "old:$bucket" "new:$bucket" --progress
     rclone check "old:$bucket" "new:$bucket"
   done
   ```

3. Pause uploads, run the copy and check once more.
4. Point `S3_ENDPOINT`, `S3_EXTERNAL_ENDPOINT`, `S3_PUBLIC_URL` and the keys at
   the new storage, then deploy. No database change is needed.
5. Play old and new sounds. Records you did not convert in stage 2 still point at
   the old address, so keep that domain routed to storage that has the files.
6. After you are satisfied, remove `legacy-minio` from `COMPOSE_PROFILES` and
   stop the old container. Keep the volume and backups for a while.

## Rolling back

- **After stage 1:** deploy the previous compose file and image versions. The
  data did not change.
- **After stage 2:** first run `migrate-storage-urls --revert --apply` with the
  new version, give the uploads bucket anonymous read again, then deploy the
  previous version. Old versions cannot read object keys.
- **During stage 3:** put the previous storage settings back. MinIO and its
  volume were only read from. Copy back anything uploaded to the new storage in
  the meantime.
