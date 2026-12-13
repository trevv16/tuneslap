# tuneslap-frontend

## 0.2.0

### Minor Changes

- ff52ee2: Add the `AUTH_ENABLED` setting (default `true`) to turn off sign in, sign up and password reset for a public showcase site. Remove the free trial copy and point every "Try Demo" link at the demo section of the home page. With accounts off the web app makes no API calls and serves the demo sounds and images itself. Fix the see-through mobile menu. Replace the non-commercial demo air horn with a CC0 one and add a credits link under the home page demo.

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
