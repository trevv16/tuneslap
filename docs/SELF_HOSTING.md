# Self-hosting TuneSlap

This guide takes you from an empty machine to a running TuneSlap, then covers
every setting you are likely to change.

- [What you are running](#what-you-are-running)
- [Requirements](#requirements)
- [Quick start](#quick-start)
- [Settings](#settings)
- [Object storage](#object-storage)
- [Putting it on a domain](#putting-it-on-a-domain)
- [API explorer](#api-explorer)
- [Demo mode](#demo-mode)
- [Backups](#backups)
- [Upgrading](#upgrading)
- [Building from source](#building-from-source)
- [Troubleshooting](#troubleshooting)

## What you are running

TuneSlap publishes two images:

- `trevva/tuneslap-server`: the API and its background worker
- `trevva/tuneslap-frontend`: the web app

They need three things, none of which is inside those images:

- **MongoDB**, for users, boards and media records
- **Redis**, for the processing queue
- **Object storage with an S3-compatible API**, for audio and images

`docker-compose.selfhost.yml` runs MongoDB and Redis for you. For object
storage you either switch on the bundled SeaweedFS server or point TuneSlap at
storage you already have.

The browser talks to three addresses directly: the app, the API, and the object
storage. Uploads go straight from the browser to storage through a signed URL,
and playback reads from storage. All three must be reachable from your users.

## Requirements

- Docker with Compose 2.24 or newer
- Git, to fetch the compose file and scripts
- `openssl`, to generate secrets

## Quick start

```bash
git clone https://github.com/trevv16/tuneslap.git
cd tuneslap
./scripts/init-env.sh
docker compose -f docker-compose.selfhost.yml up -d
```

`init-env.sh` writes `.env` with a fresh `JWT_SECRET`, `S3_ACCESS_KEY` and
`S3_SECRET_KEY`, and turns on the bundled storage. It never overwrites an
existing `.env`. There are no default passwords: Compose refuses to start until
those three are set.

Then open <http://localhost:3001/auth/signup> and create your account. Add a
sound in the library, process it, and assign it to a key on a board.

Check that everything is up:

```bash
docker compose -f docker-compose.selfhost.yml ps
curl http://localhost:8082/health
docker compose -f docker-compose.selfhost.yml logs s3-init
```

`s3-init` creates the two buckets and exits. That is expected.

Every port is bound to `127.0.0.1`, so nothing is reachable from other machines
until you decide it should be. MongoDB and Redis have no published port at all.

## Settings

All settings go in `.env` next to the compose file. Apply a change with
`docker compose -f docker-compose.selfhost.yml up -d`.

### Required

- `JWT_SECRET`: signs login tokens. Changing it signs everyone out.
- `S3_ACCESS_KEY` and `S3_SECRET_KEY`: storage credentials. With the bundled
  server, these become its admin keys.

### Compose

- `COMPOSE_PROFILES`: optional services, comma separated. `storage` runs the
  bundled S3 server, `docs` runs the API explorer.
- `TUNESLAP_VERSION`: image tag, `latest` by default. Pin a release such as
  `0.2.0` so upgrades happen when you choose.
- `TUNESLAP_SERVER_IMAGE`, `TUNESLAP_FRONTEND_IMAGE`: use your own registry.
- `APP_BIND`, `APP_PORT`: where the web app listens, `127.0.0.1:3001`.
- `API_BIND`, `API_PORT`: where the API listens, `127.0.0.1:8082`.
- `S3_BIND`, `S3_PORT`: where the bundled storage listens, `127.0.0.1:8333`.
- `DOCS_PORT`: API explorer port, `8081`.

### Addresses

- `API_URL`: the API as browsers reach it, including `/api/v1`. Read when the
  container starts, so the published image works on any domain.
- `CORS_ALLOWED_ORIGINS`: comma separated origins allowed to call the API and
  storage, normally your app's address. `*` is not accepted.

### Object storage

- `S3_ENDPOINT`: the S3 API as the server container reaches it. Unset means the
  bundled server. Set but empty (`S3_ENDPOINT=`) means AWS S3.
- `S3_EXTERNAL_ENDPOINT`: the S3 API as browsers reach it, used for signed
  upload and download URLs. Follows the same unset and empty rules.
- `S3_PUBLIC_URL`: base address that media bucket objects are served from. Set
  it for a CDN or a custom domain. The object key is appended to it, so include
  the bucket name if your address needs one. Empty means
  `S3_EXTERNAL_ENDPOINT/MEDIA_BUCKET`.
- `S3_FORCE_PATH_STYLE`: `true` addresses buckets as `endpoint/bucket`,
  `false` as `bucket.endpoint`. By default it is `true` whenever `S3_ENDPOINT`
  is set, and `false` for AWS.
- `S3_REGION`: `us-east-1` by default.
- `MEDIA_BUCKET`: processed audio and images, `tuneslap-media`.
- `USER_UPLOADS_BUCKET`: raw uploads, `tuneslap-uploads`. It must differ from
  the media bucket.

The database stores object keys, not addresses, so you can change the endpoint,
public URL or bucket names later without rewriting any records. Move the
objects, change the settings, restart.

### Behaviour

- `DEMO_MODE`: `false` by default. Read [Demo mode](#demo-mode) before turning
  it on.
- `MAX_STORAGE_BYTES`: storage allowance per user. Empty means no limit.
- `MAX_UPLOAD_BYTES`: largest single file the API issues an upload URL for, in
  bytes. Empty means 104857600 (100 MiB).
- `TRUSTED_PROXIES`: reverse proxies whose `X-Forwarded-For` header is believed,
  as IP addresses or CIDR ranges, comma separated. Empty means none. See
  [Putting it on a domain](#putting-it-on-a-domain).
- `AUTH_ENABLED`: `true` by default. `false` turns off sign in, sign up and
  password reset. See [Accounts](DEPLOYMENT.md#accounts).
- `DATABASE`: MongoDB database name, `tuneslap`.
- `MONGODB_URI`: set this to use an external MongoDB.
- `REDIS_URL` (`host:port`) and `REDIS_PASSWORD`: set these to use an external
  Redis.

## Object storage

TuneSlap works with any storage that speaks the S3 API. It needs:

- Signed `PUT` and `GET` URLs
- Two buckets
- Anonymous `GetObject` on the media bucket only. The uploads bucket stays
  private.
- CORS on both buckets allowing `GET`, `HEAD` and `PUT` from your app's origin

Never give anonymous users write, delete or list access to either bucket. Be
careful with shortcuts such as "make public", which on some servers grants all
of them.

### Bundled SeaweedFS

[SeaweedFS](https://github.com/seaweedfs/seaweedfs) is an Apache-2.0 object
store with an S3 API. With `COMPOSE_PROFILES=storage` the compose file runs it,
keeps its data in the `s3_data` volume, and runs `scripts/init-buckets.sh` to
create the buckets with the access rules above.

It is a single node with no redundancy, so back up the volume.

### About MinIO

Earlier versions of TuneSlap shipped MinIO. The MinIO community edition is no
longer maintained: it stopped publishing Docker images in October 2025, was
marked "no longer maintained" in February 2026, and its repository was archived
in April 2026. It receives no further security fixes, so TuneSlap no longer
bundles it.

It still speaks S3, so you can point TuneSlap at a MinIO server you already run.
If you have data in the old bundled MinIO, follow
[Migrating from MinIO](MIGRATING_FROM_MINIO.md).

### Your own S3-compatible server or provider

1. Remove `storage` from `COMPOSE_PROFILES`.
2. Set the keys and both endpoints:

   ```bash
   S3_ENDPOINT=https://s3.example.com
   S3_EXTERNAL_ENDPOINT=https://s3.example.com
   S3_ACCESS_KEY=your-key
   S3_SECRET_KEY=your-secret
   MEDIA_BUCKET=my-tuneslap-media
   USER_UPLOADS_BUCKET=my-tuneslap-uploads
   ```

3. Create the buckets. If your provider supports bucket policies and CORS
   through the S3 API, the script does it, using the AWS CLI:

   ```bash
   AWS_ACCESS_KEY_ID=your-key AWS_SECRET_ACCESS_KEY=your-secret \
   MEDIA_BUCKET=my-tuneslap-media USER_UPLOADS_BUCKET=my-tuneslap-uploads \
   APP_ORIGINS=https://app.example.com \
   ./scripts/init-buckets.sh https://s3.example.com
   ```

   Otherwise set the same rules in the provider's console.
4. Start TuneSlap.

### AWS S3

Create both buckets in your region first. Then leave both endpoints empty:

```bash
S3_ENDPOINT=
S3_EXTERNAL_ENDPOINT=
S3_REGION=eu-west-1
```

Run `scripts/init-buckets.sh` with no endpoint argument to apply CORS and the
media policy. AWS blocks public bucket policies by default, so either allow one
on the media bucket, or keep it private behind CloudFront and set
`S3_PUBLIC_URL` to the distribution address.

The server needs `s3:GetObject`, `s3:PutObject` and `s3:DeleteObject` on the
objects of both buckets, and `s3:ListBucket` on the buckets.

### Cloudflare R2

R2 does not take S3 bucket policies. Create the buckets in the dashboard, enable
public access on the media bucket only (a custom domain or the `r2.dev`
address), and add a CORS rule to both. Then set:

```bash
S3_ENDPOINT=https://ACCOUNT_ID.r2.cloudflarestorage.com
S3_EXTERNAL_ENDPOINT=https://ACCOUNT_ID.r2.cloudflarestorage.com
S3_PUBLIC_URL=https://media.example.com
S3_REGION=auto
```

## Putting it on a domain

Put a reverse proxy with TLS in front of the app, the API and storage. Browsers
block audio and uploads that mix `https` pages with `http` addresses, so all
three need TLS.

With [Caddy](https://caddyserver.com) running on the same machine:

```text
app.example.com {
    reverse_proxy 127.0.0.1:3001
}

api.example.com {
    reverse_proxy 127.0.0.1:8082
}

s3.example.com {
    reverse_proxy 127.0.0.1:8333
}
```

And in `.env`:

```bash
API_URL=https://api.example.com/api/v1
CORS_ALLOWED_ORIGINS=https://app.example.com
S3_EXTERNAL_ENDPOINT=https://s3.example.com
```

Leave `S3_ENDPOINT` unset so the server keeps talking to storage inside Docker.
Then run `docker compose -f docker-compose.selfhost.yml up -d`, which also
updates the bucket CORS rules.

If you use a different proxy, it must pass the original `Host` header to storage.
Signed URLs are only valid for the host they were signed for. Allow request
bodies large enough for your biggest upload.

The API limits requests per client address. Behind a proxy every user appears
as the proxy and shares one limit until you set `TRUSTED_PROXIES` to the address
the API sees the proxy connect from. For a proxy on the Docker host that is
normally the gateway of the compose network, and the request log shows it:

```bash
docker compose -f docker-compose.selfhost.yml logs server
```

```bash
TRUSTED_PROXIES=172.18.0.1
```

Trust only your proxy. Anyone connecting from a trusted address can claim to be
any client.

Never expose MongoDB or Redis to the internet.

Anyone who can reach the app can create an account. If that is not what you
want, restrict access at the proxy or keep the install on a private network.

## API explorer

The explorer is an optional developer tool. Add `docs` to `COMPOSE_PROFILES`:

```bash
COMPOSE_PROFILES=storage,docs
```

It is built from the `openapi/` folder and served on <http://localhost:8081>.
"Try it out" calls the address in `API_URL`, and the explorer's own origin must
be listed in `CORS_ALLOWED_ORIGINS`.

## Demo mode

`DEMO_MODE=true` is for running a public demo. It seeds a demo board, limits
uploads, and **once an hour deletes every account except the demo user, with all
their boards and media**. Never enable it on an install whose data you want to
keep.

## Backups

Two things hold your data: MongoDB and object storage. Back up both together.

```bash
# Database
docker compose -f docker-compose.selfhost.yml exec -T mongodb \
  mongodump --archive --gzip > tuneslap-mongo.archive.gz

# Bundled storage: stop it, archive the volume, start it again
docker compose -f docker-compose.selfhost.yml stop s3
docker run --rm -v tuneslap_s3_data:/data:ro -v "$PWD":/backup alpine \
  tar czf /backup/tuneslap-s3.tar.gz -C /data .
docker compose -f docker-compose.selfhost.yml start s3
```

The volume name starts with the project name, normally the folder name. Check it
with `docker volume ls`.

To restore the database:

```bash
docker compose -f docker-compose.selfhost.yml exec -T mongodb \
  mongorestore --archive --gzip < tuneslap-mongo.archive.gz
```

## Upgrading

```bash
git pull
docker compose -f docker-compose.selfhost.yml pull
docker compose -f docker-compose.selfhost.yml up -d
```

Read the [changelog](../CHANGELOG.md) first and take a backup.

Records created before object keys were introduced hold full storage addresses.
They keep working while those addresses do. To convert them, see what would
change, then apply it:

```bash
docker compose -f docker-compose.selfhost.yml run --rm server ./main migrate-storage-urls
docker compose -f docker-compose.selfhost.yml run --rm server ./main migrate-storage-urls --apply
```

- `--from https://old-s3.example.com` also converts addresses on an endpoint you
  no longer use. Repeat it for several.
- `--revert --apply` turns keys back into full addresses, which you need before
  returning to an older version.

The command only touches URL fields, and running it twice is harmless.

## Building from source

```bash
./scripts/init-env.sh
docker compose -f docker-compose.prod.yml up -d --build
```

## Troubleshooting

**Compose says a required variable is missing.** Run `./scripts/init-env.sh`, or
add the variable to `.env`.

**The server exits or restarts.** Read
`docker compose -f docker-compose.selfhost.yml logs server`. It names any
missing setting.

**`s3-init` failed.** Read its logs. "Storage did not answer, or the keys were
rejected" usually means the keys in `.env` changed after the storage was first
started, or the endpoint is wrong.

**Uploads fail with a 500 and the bundled storage logs "disk free" or "Not
enough data nodes".** The disk is nearly full. SeaweedFS stops accepting writes
when less than 1% is free. Free some space, then restart the `s3` service.

**Uploads fail in the browser.** Open the browser console. A CORS error means
your app's origin is not in `CORS_ALLOWED_ORIGINS` or the bucket CORS rules. A
connection error means `S3_EXTERNAL_ENDPOINT` is not reachable from the browser.

**`SignatureDoesNotMatch`.** `S3_EXTERNAL_ENDPOINT` differs from the address the
browser really uses, or the proxy rewrites the `Host` header.

**Sounds do not play (403).** The media bucket does not allow anonymous reads of
objects, or `S3_PUBLIC_URL` is wrong.

**The app cannot reach the API.** `API_URL` must work from the user's browser,
not only from the server. Open `http://localhost:3001/env.js` (or the same path
on your domain) to see what the browser was given.

**`429 Too Many Requests`.** The API limits each client address. Behind a proxy
every user appears as the proxy's address and shares one limit until
`TRUSTED_PROXIES` is set.
