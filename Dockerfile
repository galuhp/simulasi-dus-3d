# Stage 1: Build Vue SPA
FROM node:22-alpine AS web-builder
WORKDIR /app/web
COPY web/package*.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

# Stage 2: Build Go binary
FROM golang:1.24-alpine AS go-builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/server ./cmd/server

# Stage 3: Runtime
FROM alpine:3.21
WORKDIR /app
COPY --from=go-builder /app/server /app/server
COPY --from=web-builder /app/web/dist /app/web/dist
ENV PORT=8080
ENV STATIC_DIR=/app/web/dist
EXPOSE 8080
CMD ["/app/server"]
