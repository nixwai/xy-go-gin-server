FROM golang:1.26-bookworm AS builder

WORKDIR /src

RUN apt-get -o Acquire::Retries=5 update \
    && apt-get -o Acquire::Retries=5 install -y --no-install-recommends \
        build-essential \
        pkg-config \
        libvips-dev \
    && rm -rf /var/lib/apt/lists/*

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=1 go build -tags=libvips -trimpath -buildvcs=false -ldflags="-s -w" -o /out/server ./cmd/server \
    && CGO_ENABLED=1 go build -tags=libvips -trimpath -buildvcs=false -ldflags="-s -w" -o /out/migrate ./cmd/migrate \
    && CGO_ENABLED=1 go build -tags=libvips -trimpath -buildvcs=false -ldflags="-s -w" -o /out/admin-init ./cmd/admin-init

FROM debian:bookworm-slim

RUN apt-get -o Acquire::Retries=5 update \
    && apt-get -o Acquire::Retries=5 install -y --no-install-recommends \
        ca-certificates \
        libvips42 \
        tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd --system --gid 10001 app \
    && useradd --system --uid 10001 --gid app --home-dir /app --shell /usr/sbin/nologin app \
    && mkdir -p /app/uploads /app/config /app/docs /app/migrations \
    && chown -R app:app /app

WORKDIR /app

COPY --from=builder --chown=app:app /out/server ./server
COPY --from=builder --chown=app:app /out/migrate ./migrate
COPY --from=builder --chown=app:app /out/admin-init ./admin-init
COPY --chown=app:app config ./config
COPY --chown=app:app docs/openapi.yaml ./docs/openapi.yaml
COPY --chown=app:app migrations ./migrations

RUN chmod 0555 ./server ./migrate ./admin-init \
    && chmod 0750 /app/uploads

USER app

EXPOSE 3000

CMD ["./server"]