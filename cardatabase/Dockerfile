# --- стадия сборки ---
FROM golang:1.26.0-alpine AS build
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o server .

# --- финальный образ ---
FROM alpine:3.20
WORKDIR /app
COPY --from=build /app/server /app/server

EXPOSE 8080
ENTRYPOINT ["/app/server"]