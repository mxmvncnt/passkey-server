# sqlc generation stage
FROM sqlc/sqlc:1.31.1 AS sqlc-generator

WORKDIR /app
COPY sqlc.yaml ./
COPY database/ ./database/

RUN ["/workspace/sqlc", "generate"]

# Build stage
FROM golang:1.27.5-alpine3.25 AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY --exclude=database/ . .
COPY --from=sqlc-generator /app/database/ ./database/

RUN CGO_ENABLED=0 GOOS=linux go build -o passkey-server

# Main image
FROM scratch

COPY --from=alpine:3.25 /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

WORKDIR /app
COPY --from=builder /app/passkey-server ./

USER 65532:65532
ENTRYPOINT ["/app/passkey-server"]
