---
"tuneslap": minor
"tuneslap-frontend": minor
---

Self-hosting with any S3-compatible object storage. MinIO, which is no longer
maintained, is no longer bundled. Breaking changes for existing deployments:
compose files have no default secrets, demo mode is off unless `DEMO_MODE=true`,
and allowed origins come from `CORS_ALLOWED_ORIGINS`. Read
`docs/MIGRATING_FROM_MINIO.md` before upgrading.
