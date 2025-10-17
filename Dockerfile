FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY test_server.go .

RUN go build -o /tcp-test-server test_server.go

FROM alpine:latest
WORKDIR /
COPY --from=builder /tcp-test-server .

EXPOSE 22
CMD ["/tcp-test-server"]