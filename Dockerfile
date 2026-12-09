# syntax=docker/dockerfile:1

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /out/app .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=build /out/app /app/app
COPY public /app/public
COPY docker/start.sh /app/start.sh
RUN chmod +x /app/start.sh && mkdir -p storage/database storage/app/public storage/logs
ENV SERVER_HOST=0.0.0.0
ENV SERVER_PORT=8000
EXPOSE 8000
CMD ["/app/start.sh"]
