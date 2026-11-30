FROM golang:1.23-alpine AS build
WORKDIR /src
COPY . .
RUN go mod tidy && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /pulse-api ./cmd/api

FROM alpine:3.20
RUN adduser -D -u 10001 app && apk add --no-cache ca-certificates
USER app
COPY --from=build /pulse-api /pulse-api
EXPOSE 8080
CMD ["/pulse-api"]
