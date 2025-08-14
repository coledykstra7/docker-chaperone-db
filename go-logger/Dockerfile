FROM golang:1.21-alpine AS builder
WORKDIR /app/src
COPY src/ ./
RUN go mod tidy && go build -o /app/go-logger main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/go-logger .
EXPOSE 8080
CMD ["./go-logger"]
