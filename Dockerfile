# syntax=docker/dockerfile:1

# Build the Inertia/React frontend (assets land in public/build).
FROM node:24-alpine AS assets
WORKDIR /app
COPY package.json package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
COPY public ./public
RUN npm run build

# Build the Go binary (migrations and views are embedded; SQLite driver is pure Go).
FROM golang:1.27-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
COPY --from=assets /app/public/build ./public/build
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -o app .

# Runtime: binary + public/ + writable storage/, nothing else.
FROM alpine:3
RUN adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=build /app/app ./
COPY --from=build /app/public ./public
COPY --from=build --chown=appuser:appuser /app/storage ./storage
COPY docker/entrypoint.sh /usr/local/bin/ccis-entrypoint.sh
RUN chmod +x /usr/local/bin/ccis-entrypoint.sh
USER appuser
EXPOSE 8000
ENTRYPOINT ["ccis-entrypoint.sh"]
CMD ["./app"]
