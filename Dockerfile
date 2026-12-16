FROM golang:1.23-alpine AS build

RUN apk add --no-cache ca-certificates

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN mkdir -p /out/rootfs/etc/ssl/certs && \
    cp /etc/ssl/certs/ca-certificates.crt /out/rootfs/etc/ssl/certs/ca-certificates.crt && \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/rootfs/mech-notice-bot .

FROM scratch

COPY --from=build /out/rootfs/ /

ENTRYPOINT ["/mech-notice-bot"]
CMD ["--config", "/etc/mech-notice/config.yaml"]
