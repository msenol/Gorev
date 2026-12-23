# The binary embeds the Web UI, which is built here: it is not in the repository
FROM node:22-alpine AS web-ui

WORKDIR /src

COPY gorev-web/package.json gorev-web/
RUN cd gorev-web && npm install --no-audit --no-fund

COPY gorev-web/ gorev-web/
# vite writes the build to gorev-mcpserver/cmd/gorev/web/dist, where the binary embeds it
RUN cd gorev-web && npm run build

# The layout of the repository, which scripts/build-binary.sh expects: the script
# builds the binary as it does for a release, with the version, the time and the
# commit in it. The commit is given at the build; a build without it says unknown
FROM golang:1.23-alpine AS builder

# scripts/build-binary.sh is written for bash
RUN apk add --no-cache bash

ARG GIT_COMMIT=unknown
WORKDIR /src

COPY gorev-mcpserver/go.mod gorev-mcpserver/go.sum gorev-mcpserver/
RUN cd gorev-mcpserver && go mod download

COPY gorev-mcpserver/ gorev-mcpserver/
COPY scripts/build-binary.sh scripts/

COPY --from=web-ui /src/gorev-mcpserver/cmd/gorev/web/dist ./gorev-mcpserver/cmd/gorev/web/dist

RUN VERSION="v$(grep '^VERSION' gorev-mcpserver/Makefile | cut -d '=' -f 2 | tr -d ' \rv')" && \
    GITHUB_SHA="$GIT_COMMIT" scripts/build-binary.sh "$VERSION" linux "$(go env GOARCH)" /usr/local/bin/gorev

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS calls
RUN apk add --no-cache ca-certificates && adduser -D -g '' gorev

# Create directories for data
RUN mkdir -p /workspace /data && chown -R gorev:gorev /workspace /data

# Copy the binary from builder
COPY --from=builder /usr/local/bin/gorev /usr/local/bin/gorev

# Switch to non-root user
USER gorev

# Set working directory
WORKDIR /workspace

# Default port
EXPOSE 5082

# Volume for persistent data
VOLUME ["/data", "/workspace"]

# The server listens on every interface inside the container, so that a port of
# the host reaches it. Outside the container the API has no login: compose
# publishes the port on the host only
ENV GOREV_API_HOST=0.0.0.0

# The key which seals the keys of the AI providers lives in the volume /data, so that
# the AI configurations keep working when the container is made again
ENV GOREV_SECRET_KEY_FILE=/data/ai.key

# Run server in foreground (daemon mode not suitable for containers)
CMD ["gorev", "serve", "--api-port", "5082"]
