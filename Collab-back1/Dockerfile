# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o appbinary .

FROM alpine:3.20
RUN apk add --no-cache ca-certificates

WORKDIR /app
COPY --from=builder /app/appbinary /app/appbinary
COPY --from=builder /app/openapi.yaml /app/openapi.yaml

EXPOSE 8080
ENV PORT=8080
CMD ["./appbinary"]