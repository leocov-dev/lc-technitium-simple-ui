FROM golang:1.26-alpine AS builder

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG VERSION_TAG=dev
ARG TARGETOS=linux
ARG TARGETARCH=amd64
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -ldflags "-s -w -X 'lc-technitium-simple-ui/internal/buildinfo.VersionTag=${VERSION_TAG}'" \
    -o /out/technitium-proxy ./cmd/server

FROM gcr.io/distroless/base-debian12:nonroot

WORKDIR /app

COPY --from=builder /out/technitium-proxy /app/technitium-proxy
COPY --from=builder /src/templates /app/templates
COPY --from=builder /src/static /app/static

EXPOSE 8080

ENTRYPOINT ["/app/technitium-proxy"]
