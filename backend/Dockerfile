# Build stage: compile the API and the seed command.
FROM golang:1.27-alpine AS build

WORKDIR /src

# Cache the module download before copying the source.
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
    && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed

# Run stage: a small image with the two binaries.
FROM alpine:3.20

RUN adduser -D -H -u 10001 app \
    && mkdir -p /app/uploads \
    && chown -R app:app /app

WORKDIR /app
COPY --from=build /out/api /app/api
COPY --from=build /out/seed /app/seed

USER app
ENV APP_HOST=0.0.0.0 \
    APP_PORT=8080 \
    UPLOAD_DIR=/app/uploads

EXPOSE 8080
VOLUME ["/app/uploads"]

CMD ["/app/api"]
