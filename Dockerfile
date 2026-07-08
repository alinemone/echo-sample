# Multi-stage build producing one image that runs any of the four binaries
# (entry.sh picks by argument — Titan-friendly: same image, different command).
#
# NOTE (pre-publish): until the backbone modules are pushed to a git host,
# build with the parent directory as context so the workspace resolves them:
#   docker build -f go-service-template/Dockerfile -t my-service ..   (from F:\projects)
# After publishing backbone, switch context to the service directory and
# drop the go.work COPY lines.

FROM golang:1.26-alpine AS build
WORKDIR /src

# Workspace layout: backbone modules + the service.
COPY backbone/ /src/backbone/
COPY go-service-template/ /src/go-service-template/

WORKDIR /src/go-service-template
RUN go mod download || true
RUN CGO_ENABLED=0 go build -o /out/api ./cmd/api && \
    CGO_ENABLED=0 go build -o /out/worker ./cmd/worker && \
    CGO_ENABLED=0 go build -o /out/scheduler ./cmd/scheduler && \
    CGO_ENABLED=0 go build -o /out/console ./cmd/console

FROM alpine:3.20
# tzdata is REQUIRED: the scheduler loads Asia/Tehran at boot.
RUN apk add --no-cache tzdata ca-certificates
WORKDIR /app
COPY --from=build /out/ /app/bin/
COPY go-service-template/resources/ /app/resources/
COPY go-service-template/entry.sh /app/entry.sh
RUN chmod +x /app/entry.sh
EXPOSE 8080
ENTRYPOINT ["/app/entry.sh"]
CMD ["api"]
