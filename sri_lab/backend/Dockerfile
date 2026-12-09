FROM registry.ctflab.local/ctffinal122026/golang:1.23.4-bookworm AS build
ENV GOTOOLCHAIN=local CGO_ENABLED=0 GOOS=linux GOARCH=amd64
WORKDIR /src
COPY . .
RUN set -eux; for s in auth results notifications gateway; do \
      go build -mod=vendor -trimpath -ldflags "-w" -o /out/$s ./services/$s; \
    done

FROM registry.ctflab.local/ctffinal122026/alpine:3.20
ARG GRPC_HEALTH_PROBE_VERSION=v0.4.34
RUN set -eux; \
    apk add --no-cache ca-certificates tzdata wget; \
    wget -qO /usr/local/bin/grpc_health_probe \
      "https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/${GRPC_HEALTH_PROBE_VERSION}/grpc_health_probe-linux-amd64"; \
    chmod +x /usr/local/bin/grpc_health_probe; \
    adduser -S -H -s /sbin/nologin app
COPY --from=build /out/ /app/
COPY entrypoint.sh /app/entrypoint.sh
ARG CACHEBUST=1
RUN set -eux; \
    chmod +x /app/entrypoint.sh; \
    printf 'JWT_SECRET=%s\nMONGO_PASSWORD=%s\n' \
      "$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')" \
      "$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')" \
      > /app/generated.env; \
    chmod 444 /app/generated.env
USER app
ENTRYPOINT ["/app/entrypoint.sh"]
