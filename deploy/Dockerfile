# Builds the Postgres-backed server. Context: repository root.
FROM golang:1.24 AS build
WORKDIR /src
COPY service ./service
COPY pgstore ./pgstore
WORKDIR /src/pgstore
RUN go mod tidy && CGO_ENABLED=0 go build -o /out/gpe-pg ./cmd/gpe-pg

FROM gcr.io/distroless/static-debian12
COPY --from=build /out/gpe-pg /gpe-pg
COPY config /config
ENV CONFIG_DIR=/config ADDR=:8080
EXPOSE 8080
ENTRYPOINT ["/gpe-pg"]
