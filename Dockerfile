FROM golang:1.25.1 AS builder
WORKDIR /app
COPY ./app .
RUN CGO_ENABLED=0 GOOS=linux go build -o todo_api ./cmd/server

FROM alpine:latest
WORKDIR ./app
COPY --from=builder ./app/todo_api . 
COPY ./app/internal/http/templates ./templates
COPY ./app/internal/infrastructure/database/migrations ./migrations
EXPOSE 8080
CMD ["./todo_api"]