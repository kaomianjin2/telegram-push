# Build stage - frontend
FROM node:20-alpine AS frontend-builder
WORKDIR /app
COPY package.json package-lock.json* ./
RUN npm ci || npm install
COPY . .
RUN npm run build

# Build stage - backend
FROM golang:1.21-alpine AS backend-builder
WORKDIR /build
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o tg-push .

# Final stage
FROM alpine:latest
WORKDIR /app
COPY --from=frontend-builder /app/dist ./dist
COPY --from=backend-builder /build/tg-push .
COPY .env.example .

EXPOSE 8080
ENV PORT=8080

CMD ["./tg-push"]
