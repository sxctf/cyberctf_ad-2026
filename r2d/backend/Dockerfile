FROM registry.ctflab.local/ctffinal122026/golang:1.26.0-bookworm AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
RUN mkdir /out && for name in radio oracle simulator agent telemetry-gw orchestrator; do CGO_ENABLED=0 go build -buildvcs=false -trimpath -o /out/$name ./cmd/$name; done

FROM registry.ctflab.local/ctffinal122026/debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates curl && rm -rf /var/lib/apt/lists/* && groupadd --gid 10001 service && useradd --uid 10001 --gid service --no-create-home service && mkdir -p /data /app && chown service:service /data
COPY --from=build /out/ /usr/local/bin/
COPY entrypoint.sh /usr/local/bin/entrypoint.sh
ARG CACHEBUST=1
RUN set -eux; \
    chmod +x /usr/local/bin/entrypoint.sh; \
    printf 'CHECKER_TOKEN=%s\nNONCE_SEED=%s\n' \
      "$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')" \
      "$(head -c 32 /dev/urandom | od -An -tx1 | tr -d ' \n')" \
      > /app/generated.env; \
    chmod 444 /app/generated.env
USER service
WORKDIR /data
ENTRYPOINT ["/usr/local/bin/entrypoint.sh"]
CMD ["oracle", "--addr", ":9100"]
