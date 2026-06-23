FROM golang:1.26.3-alpine AS builder
WORKDIR /src
COPY order/go.mod order/go.sum ./
COPY shared/ ../shared/
RUN go mod download
RUN apk update && apk add --no-cache git ca-certificates && update-ca-certificates
# RUN go install github.com/swaggo/swag/cmd/swag@latest
COPY order/ ./

# RUN swag init -g ./cmd/main.go --pd
RUN CGO_ENABLED=0 GOOS=linux go build -o ord ./cmd/main.go

FROM alpine:latest
RUN apk add --no-cache
WORKDIR /app
COPY --from=builder /src/ord ./ord
COPY --from=builder /src/config ./config
COPY --from=builder /src/.env ./.env
# COPY --from=builder /src/docs ./docs
EXPOSE 8080
CMD ["./ord"] 
