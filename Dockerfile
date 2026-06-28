FROM golang:1.23-alpine AS builder

ENV GOTOOLCHAIN=auto
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o searchcloud233-server ./cmd/server/

FROM alpine:3.19
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/searchcloud233-server .
COPY --from=builder /app/config.yaml .

EXPOSE 9000 8080
ENTRYPOINT ["./searchcloud233-server"]
CMD ["-config", "config.yaml"]
