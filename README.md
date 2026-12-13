<div align="center">
  <img src="frontend/public/logo.png" alt="TuneSlap" width="250" />
  <p><strong>The collaborative soundboard for modern creators.</strong></p>

  <img src="frontend/public/board-screenshot.png" alt="TuneSlap Board Screenshot" width="800" />

  <p>
    <a href="https://app.codacy.com/gh/trevv16/tuneslap/dashboard"><img src="https://app.codacy.com/project/badge/Grade/337b2d6d49a34d31b0a0bf59187ecef5" alt="Codacy Grade"></a>
    <a href="https://app.codacy.com/gh/trevv16/tuneslap/dashboard"><img src="https://app.codacy.com/project/badge/Coverage/337b2d6d49a34d31b0a0bf59187ecef5" alt="Codacy Coverage"></a>
    <a href="https://go.dev/"><img src="https://img.shields.io/badge/Go-1.25.6-00ADD8?logo=go&logoColor=white" alt="Go"></a>
    <a href="https://nextjs.org/"><img src="https://img.shields.io/badge/Next.js-16-black?logo=next.js" alt="Next.js"></a>
    <a href="LICENSE"><img src="https://img.shields.io/badge/License-MIT-yellow.svg" alt="License: MIT"></a>
  </p>

  <p>
    <a href="docs/SELF_HOSTING.md">Self-hosting</a> •
    <a href="#for-developers">For Developers</a> •
    <a href="docs/CONTRIBUTING.md">Contributing</a>
  </p>
</div>

---

TuneSlap is a powerful, self-hosted soundboard designed for podcasters, streamers, and production teams. It brings your audio effects to life with instant playback, real-time collaboration, and professional-grade audio manipulation tools—all in your browser.

Say goodbye to clunky desktop apps and rigid file structures. With TuneSlap, you can organize, edit, and play your sounds from anywhere.

## Why TuneSlap?

### 🎛️ Total Control

Customize every aspect of your soundboard. Drag and drop to organize buttons, assign custom images, and set colors to match your workflow.

### 🤝 Built for Teams

Invite your co-hosts and producers to collaborate. Changes happen in real-time, so everyone is always looking at the same board.

### 🎧 Professional Audio Tools

No need for external editors. Trim clips, add fade-in/out effects, adjust playback speed, and loop tracks directly within the app.

### 🔒 Privacy First

Self-hosted and secure. You own your data, your audio files, and your user accounts.

## Quick Start

Run TuneSlap on your own machine or server with Docker. The
**[Self-hosting guide](docs/SELF_HOSTING.md)** covers installation, object
storage, domains, backups and upgrades.

Coming from a version that bundled MinIO? Read
[Migrating from MinIO](docs/MIGRATING_FROM_MINIO.md) before you upgrade.

For local development, see the
[Contributing Guidelines](docs/CONTRIBUTING.md).

## For Developers

TuneSlap is built with a modern, performance-focused stack.

### Frontend

- **Next.js 16** & **React 19** - The latest in modern web development.
- **TypeScript** - For type-safe, maintainable code.
- **TanStack Query** - Efficient data fetching and state management.
- **Web Audio API** - Native browser audio processing.

### Backend

- **Go (Fiber)** - High-performance API server.
- **MongoDB** - Flexible document storage.
- **Redis + Asynq** - Fast caching and background job queues.
- **FFmpeg** - Industrial-strength media processing.

### API & Documentation

Explore the full API documentation in our [OpenAPI explorer](https://openapi.tuneslap.com) or view the specification in `openapi/openapi.yaml`. The explorer lets you browse all endpoints, see request/response schemas, and try out API calls directly.

For details on media uploads, storage, and processing, see the [Media System documentation](docs/media/README.md).

## Contributing

We love contributions! whether it's a bug fix, new feature, or documentation update.
Please read our [Contributing Guidelines](docs/CONTRIBUTING.md) to get started.

## License

TuneSlap is open source software licensed under the [MIT License](LICENSE).
