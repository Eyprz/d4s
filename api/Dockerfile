FROM golang:1.26-trixie AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o d4s ./cmd/d4s/main.go

FROM alpine:3.19
RUN apk --no-cache add ca-certificates curl
WORKDIR /app

COPY --from=builder /app/d4s .

EXPOSE 8080

ENTRYPOINT ["/app/d4s", "--node-dummy"]
