FROM golang:1.27-alpine AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/ordersystem ./cmd/ordersystem

FROM alpine:3.22

RUN apk add --no-cache ca-certificates \
    && adduser -D -u 65532 app
USER app

COPY --from=build /out/ordersystem /usr/local/bin/ordersystem

EXPOSE 8000 50051 8080

ENTRYPOINT ["ordersystem"]
