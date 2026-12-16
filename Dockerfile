# Multi-stage build for Davtro Go backend (davtrogomysql)
FROM golang:1.24-alpine AS builder
WORKDIR /app
RUN apk add --no-cache gcc g++ make
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /server ./cmd/server

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /server /server
EXPOSE 8080
ENV SERVER_ADDRESS=:8080
ENV MYSQL_HOST=mysql
ENV MYSQL_PORT=3306
ENV MYSQL_USER=davtro
ENV MYSQL_DB=davtro
ENV MYSQL_SSLMODE=disable
# MYSQL_PASSWORD is intentionally NOT set here (sensitive data). Injected at runtime via K8s Secret / docker-compose.
CMD ["/server"]
