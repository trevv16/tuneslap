# tuneslap

## 0.3.0

### Minor Changes

- 2fc3773: Self-hosting with any S3-compatible object storage. MinIO, which is no longer
  maintained, is no longer bundled. Breaking changes for existing deployments:
  compose files have no default secrets, demo mode is off unless `DEMO_MODE=true`,
  and allowed origins come from `CORS_ALLOWED_ORIGINS`. Read
  `docs/MIGRATING_FROM_MINIO.md` before upgrading.

## 0.2.0

### Minor Changes

- ff52ee2: Add the `AUTH_ENABLED` setting (default `true`) to turn off sign in, sign up and password reset for a public showcase site. Remove the free trial copy and point every "Try Demo" link at the demo section of the home page. With accounts off the web app makes no API calls and serves the demo sounds and images itself. Fix the see-through mobile menu. Replace the non-commercial demo air horn with a CC0 one and add a credits link under the home page demo.

## 0.1.1

### Patch Changes

- a27a79a: Fix silent demo soundboard by shipping demo audio assets in the server image.

  The final stage of `server/Dockerfile` copied only the compiled binary, so the eight
  demo mp3s committed at `server/assets/demo/` never reached the runtime image. All
  three paths probed by `findDemoAudioFile` missed, demo seeding skipped every upload
  (`Demo media seeding completed: 0/8 files uploaded`), and the homepage soundboard
  served audio URLs that 404. This only affected built images; local dev bind-mounts
  `./server:/app`, which masked it.

## 0.1.0

### Minor Changes

- e0e710d: Initial public release of TuneSlap - the collaborative soundboard for creators.

  **Core Technologies:**

  - Frontend: Next.js 16, React 19, TypeScript, TanStack Query
  - Backend: Go (Fiber), MongoDB, Redis, FFmpeg
  - Real-time collaboration and Web Audio API

  **What's Included:**

  - Self-hosted soundboard with instant playback
  - Team collaboration with real-time sync
  - Audio editing tools (trim, fade, speed, loop)
  - Customizable boards with drag-and-drop organization

  Check the [issues tab](https://github.com/trevv16/tuneslap/issues) for upcoming features and roadmap.
