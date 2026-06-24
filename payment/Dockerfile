FROM golang:1.26.3-alpine AS builder
WORKDIR /src
COPY payment/go.mod payment/go.sum ./
COPY shared/ ../shared/
RUN go mod download
RUN apk update && apk add --no-cache git ca-certificates && update-ca-certificates
# RUN go install github.com/swaggo/swag/cmd/swag@latest
COPY payment/ ./

# RUN swag init -g ./cmd/main.go --pd
RUN CGO_ENABLED=0 GOOS=linux go build -o pay ./cmd/main.go

FROM alpine:latest
RUN apk add --no-cache
WORKDIR /app
COPY --from=builder /src/pay ./pay
COPY --from=builder /src/config ./config
COPY --from=builder /src/.env ./.env
# COPY --from=builder /src/docs ./docs
CMD ["./pay"] 
