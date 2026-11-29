# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
ARG VERSION=dev
RUN go build -ldflags "-s -w -X main.version=${VERSION}" -o git-hours .

FROM alpine:3.24 AS app_prod
LABEL org.opencontainers.image.title="git-hours" \
	org.opencontainers.image.description="Utility to calculate working hours using git commits." \
	org.opencontainers.image.source="https://github.com/matiboux/git-hours" \
	org.opencontainers.image.url="https://github.com/matiboux/git-hours" \
	org.opencontainers.image.documentation="https://github.com/matiboux/git-hours#readme" \
	org.opencontainers.image.licenses="BSD-3-Clause"
RUN apk add --no-cache git \
	&& git config --system --add safe.directory '*'
WORKDIR /app
COPY --from=builder /app/git-hours /usr/local/bin/git-hours
ENTRYPOINT ["git-hours"]
