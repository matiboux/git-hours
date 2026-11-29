# syntax=docker/dockerfile:1
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
ARG VERSION=dev
RUN go build -ldflags "-s -w -X main.version=${VERSION}" -o git-hours .

FROM alpine:3.24 AS app_prod
RUN apk add --no-cache git \
	&& git config --system --add safe.directory '*'
WORKDIR /app
COPY --from=builder /app/git-hours /usr/local/bin/git-hours
ENTRYPOINT ["git-hours"]
