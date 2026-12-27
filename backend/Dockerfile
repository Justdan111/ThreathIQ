FROM golang:1.27-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /threatiq ./cmd/threatiq

FROM alpine:3
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app && install -d -o app /data/uploads
USER app
ENV APP_ENV=production ADDR=:8080 UPLOAD_DIR=/data/uploads
VOLUME /data/uploads
EXPOSE 8080
COPY --from=build /threatiq /threatiq
ENTRYPOINT ["/threatiq"]
