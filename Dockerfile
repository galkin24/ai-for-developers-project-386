# Образ сервиса: только Go-бэкенд (REST :8080, gRPC :9090), фронтенд в образ не входит.
# Версия Go задаётся только в mise.toml и передаётся при сборке (без неё сборка падает):
#   docker build --build-arg GO_VERSION="$(mise current go)" .
# Runtime-образ закреплён по digest.

ARG GO_VERSION=set-by-build-arg-from-mise-toml
FROM golang:${GO_VERSION}-trixie AS build
WORKDIR /src
COPY server/go.mod server/go.sum ./
RUN go mod download
COPY server/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api

FROM gcr.io/distroless/static-debian13:nonroot@sha256:8ce6dd87e9823c5b48dcfb2c8604714ccb351ce59607327bcc4957448da279b5
COPY --from=build /out/api /api
ENV HTTP_PORT=8080 GRPC_PORT=9090
EXPOSE 8080 9090
USER nonroot:nonroot
ENTRYPOINT ["/api"]
