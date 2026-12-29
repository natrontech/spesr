# syntax=docker/dockerfile:1.7

# Build the frontend
FROM node:24-alpine AS frontend
RUN corepack enable
WORKDIR /src
COPY package.json pnpm-workspace.yaml pnpm-lock.yaml ./
COPY frontend/package.json ./frontend/
RUN pnpm --filter spesr-frontend install --frozen-lockfile
COPY frontend ./frontend
RUN pnpm build

# Build the server with the frontend embedded
FROM golang:1.27-alpine AS backend
ARG VERSION=dev
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend ./
COPY --from=frontend /src/backend/frontend/dist ./frontend/dist
RUN CGO_ENABLED=0 go build \
    -trimpath \
    -ldflags "-s -w -X github.com/natrontech/spesr/backend/internal/common.Version=${VERSION}" \
    -o /out/spesr \
    ./cmd/spesr

FROM alpine
# The IDs are those of the images before 2.0, so the server can write to a volume they created
RUN addgroup -g 101 -S spesr \
  && adduser -u 100 -S -G spesr spesr \
  && mkdir /data \
  && chown spesr:spesr /data
# poppler-utils prepares PDFs for the AI model
RUN apk add --no-cache ca-certificates poppler-utils tini
COPY --from=backend /out/spesr /usr/local/bin/spesr

ENV DATA_DIR=/data
VOLUME /data
EXPOSE 8090
USER 100
ENTRYPOINT ["/sbin/tini", "--", "spesr"]
