FROM golang:1.21-bullseye AS builder
WORKDIR /app
COPY go.mod ./
RUN go mod download
COPY . .
RUN go mod tidy
RUN CGO_ENABLED=1 GOOS=linux go build -o server .

FROM debian:bullseye-slim
RUN apt-get update && apt-get install -y ca-certificates && rm -rf /var/lib/apt/lists/*
WORKDIR /app
COPY --from=builder /app/server .
COPY --from=builder /app/pkg ./pkg
COPY --from=builder /app/uploads ./uploads
EXPOSE 8080
CMD ["sh", "-c", "echo 'Backend running on http://localhost:8080' && ./server"]