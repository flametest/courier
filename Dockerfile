FROM golang:1.25-alpine AS builder
ARG GOPROXY=https://proxy.golang.org,direct
ENV CGO_ENABLED=0 GOPROXY=${GOPROXY}
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -o dist/courier cmd/courier/main.go

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /app/dist/courier /usr/local/bin/courier
# No baked-in config on purpose: deploy/server-config.yaml carries development
# credentials. Mount the real one at /etc/courier/server-config.yaml.
EXPOSE 8090
ENTRYPOINT ["courier", "--config", "/etc/courier/server-config.yaml"]
