FROM golang:1.23-alpine AS builder
WORKDIR /src
RUN apk add --no-cache git
COPY go.mod ./
RUN go mod download
COPY . .
# Ensure checksums for imported packages are present before compiling.
RUN go mod tidy
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/sqli-lab ./cmd/server

FROM alpine:3.21
WORKDIR /app
RUN apk add --no-cache ca-certificates tzdata && adduser -D -H appuser
COPY --from=builder /out/sqli-lab /app/sqli-lab
COPY db ./db
COPY templates ./templates
USER appuser
EXPOSE 5000
ENTRYPOINT ["/app/sqli-lab"]
