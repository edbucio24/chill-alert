# Stage 1: build the React page
FROM node:22-alpine AS frontend
WORKDIR /src
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# Stage 2: build the Go server
FROM golang:1.27-alpine AS backend
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -o /server .

# Stage 3: the small image that actually runs
FROM alpine:3.23
RUN apk --no-cache add ca-certificates && adduser -D app && mkdir -p /app/data && chown app /app/data
WORKDIR /app
COPY --from=backend /server ./server
COPY --from=frontend /src/dist ./static
ENV GIN_MODE=release STATIC_DIR=/app/static DB_PATH=/app/data/chillalert.db
USER app
EXPOSE 8080
CMD ["/app/server"]
