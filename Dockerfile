FROM golang:1.25.3-alpine AS builder
WORKDIR /app
COPY go.mod ./
COPY go.sum ./
RUN go mod download
COPY . ./
RUN go build -o pullrequest ./cmd/server

FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/pullrequest ./pullrequest
EXPOSE 8080
ENTRYPOINT ["./pullrequest"]