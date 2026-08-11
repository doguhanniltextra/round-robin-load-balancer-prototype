FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod .
COPY *.go .
RUN go build -o reverse-proxy .

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/reverse-proxy .
EXPOSE 8080
CMD ["./reverse-proxy"]
