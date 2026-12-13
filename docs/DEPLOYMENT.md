# Deployment Guide

To run your own TuneSlap, follow the **[Self-hosting guide](SELF_HOSTING.md)**.
This page holds notes for the other compose files and for Google Cloud Storage.

- `docker-compose.selfhost.yml`: published images, the self-hosting path
- `docker-compose.dev.yml`: development with hot reloading
- `docker-compose.prod.yml`: builds the images from source
- `docker-compose.hosted.yml`: the web app alone, as a showcase with no accounts
- `docker-compose.deploy.yml`: updates an existing deployment. If yours used the
  bundled MinIO, read [Migrating from MinIO](MIGRATING_FROM_MINIO.md) first.

For S3-compatible storage, see [Object storage](SELF_HOSTING.md#object-storage).

## Configuration

Settings are listed in the [self-hosting guide](SELF_HOSTING.md#settings). Google
Cloud Storage takes these instead of the `S3_*` settings:

```bash
STORAGE_PROVIDER=gcs
USER_UPLOADS_BUCKET=your-uploads-bucket
MEDIA_BUCKET=your-media-bucket
GOOGLE_SERVICE_ACCOUNT_EMAIL=your-service-account@project.iam.gserviceaccount.com
GOOGLE_PRIVATE_KEY_PATH=/app/keys/your-service-account-key.json
```

The compose files do not pass the `GOOGLE_*` variables to the server. Add them to
the `server` service, and mount the key file, if you use GCS.

## Accounts

`AUTH_ENABLED` (default `true`) controls whether anyone can sign in. Leave it on for a self-hosted install.

Set it to `false` for a public showcase site: the home page hides every sign in and sign up link, the `/auth/*` pages return 404, signed-in pages redirect to the home page, and the API answers signup, signin, forgot and reset with 403. Sessions issued before the change stay valid against the API until they expire (72 hours).

With it off, the web app also makes no API calls: the demo board, sounds and images are served from `frontend/public/demo`. A showcase site therefore needs only the frontend:

```bash
docker compose -f docker-compose.hosted.yml up -d
```

For a full install, set it on both the server and frontend containers (the compose files pass it to both) and recreate them. No rebuild is needed.

### Google Cloud Storage Setup

1. Create a Google Cloud Project (if you don't have one)
2. Enable the Cloud Storage API
3. Create two GCS buckets:
   - One for user uploads
   - One for processed media
4. Create a service account with Storage Admin permissions
5. Download the service account key JSON file
6. Place the key file in `server/keys/` directory
7. Update `GOOGLE_PRIVATE_KEY_PATH` to point to your key file
8. Make the key readable by the server, as described below

### Key file permissions

The server image runs as UID 10001, not root. A key file that only its owner can
read, which is how `gcloud` writes it, stops the server from starting. On a
Linux host, for a bind-mounted `server/keys/`:

```bash
sudo chown 10001:10001 server/keys/your-service-account-key.json
sudo chmod 400 server/keys/your-service-account-key.json
```

`docker-compose.deploy.yml` keeps keys in the `server_keys` volume. If your
deployment already has a key there, fix it before upgrading:

```bash
docker compose -f docker-compose.deploy.yml run --rm --no-deps --user root \
  server sh -c 'chown 10001:10001 /app/keys/*.json && chmod 400 /app/keys/*.json'
```

The `setup-keys` service in docker-compose.prod.yml will help generate keys if needed, but you'll need to have `gcloud` CLI authenticated on your host machine.
