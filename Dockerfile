FROM golang:1.27.1-bookworm AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ENV CGO_ENABLED=1
RUN go build -o /out/forum ./cmd/forum \
    && go build -o /out/migrate ./cmd/migrate

FROM debian:bookworm-slim

WORKDIR /app

RUN useradd --system --uid 10001 --create-home app \
    && mkdir -p /data \
    && chown app:app /data

COPY --from=build --chown=app:app /out/forum /app/forum
COPY --from=build --chown=app:app /out/migrate /app/migrate
COPY --from=build --chown=app:app /src/templates /app/templates
COPY --from=build --chown=app:app /src/static /app/static

ENV APP_URL=0.0.0.0 \
    PORT=8080 \
    DB_PATH=/data/forum.db

EXPOSE 8080

USER app

CMD ["/app/forum"]
