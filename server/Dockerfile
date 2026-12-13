# Start from golang base image
FROM golang:1.26-bookworm AS builder

# Install build dependencies (required for bimg/libvips) and code generation tools
# Install Node.js 24 from NodeSource for openapi-generator
# Note: Debian native packages are unpinned as versions change frequently with security updates
ARG NODEJS_VERSION=24.13.0-1nodesource1
RUN apt-get update && apt-get install -y --no-install-recommends \
    libvips-dev \
    gcc \
    pkg-config \
    default-jre-headless \
    curl \
    && curl -fsSL https://deb.nodesource.com/setup_24.x | bash - \
    && apt-get install -y --no-install-recommends nodejs=${NODEJS_VERSION} \
    && rm -rf /var/lib/apt/lists/*

# Work from project root structure so generate-types.sh paths work
WORKDIR /workspace

# Copy go mod and sum files first for caching
COPY server/go.mod server/go.sum ./server/

# Download all dependencies
WORKDIR /workspace/server
RUN go mod download

# Copy OpenAPI specs and scripts for code generation
WORKDIR /workspace
COPY openapi ./openapi
COPY scripts ./scripts
# Pins the OpenAPI generator version and where its jar is downloaded from
COPY openapitools.json ./

# Copy the server source code
COPY server ./server

# Generate Go types from OpenAPI spec using the project script
RUN npm install -g @openapitools/openapi-generator-cli swagger-cli && \
    ./scripts/generate-types.sh --backend-only

# Build the application from server directory
# CGO_ENABLED=1 is required for bimg
WORKDIR /workspace/server
RUN CGO_ENABLED=1 GOOS=linux go build -o main .

# Final stage
FROM debian:bookworm-slim

# Install runtime dependencies
# Note: Versions unpinned as Debian updates packages frequently with security fixes
RUN apt-get update && apt-get install -y --no-install-recommends \
    libvips42 \
    ffmpeg \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app

# Copy the binary from the builder stage
COPY --from=builder /workspace/server/main .

# Copy runtime assets (demo audio seeded into MinIO on startup in demo mode).
# Without these, findDemoAudioFile cannot resolve /app/assets/demo/*.mp3 and
# demo seeding silently skips every upload.
COPY --from=builder /workspace/server/assets ./assets

# Run as an unprivileged user
RUN useradd --system --uid 10001 --user-group --create-home app
USER 10001

# Set environment variables
# We do NOT set GO_ENV=production here because the application logic 
# only loads .env if GO_ENV is empty or "local".
ENV PORT=8082

# Expose the port
EXPOSE 8082

# Run the executable
CMD ["./main"]
