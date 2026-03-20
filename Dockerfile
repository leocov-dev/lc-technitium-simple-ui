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
    -o /out/server ./cmd/server

FROM scratch

WORKDIR /app

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/
COPY --from=builder /out/server /app/server
COPY --from=builder /src/templates /app/templates
COPY --from=builder /src/static /app/static

EXPOSE 8080

ENTRYPOINT ["/app/server"]
