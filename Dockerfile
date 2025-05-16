# Backend Dockerfile - Multi-stage build for Go services
FROM golang:1.22-alpine AS backend-builder

WORKDIR /app

# Copy go.mod and go.sum
COPY backend/go.mod backend/go.sum ./

# Download dependencies
RUN go mod download

# Copy the backend source code
COPY backend/ .

# Build the backend services
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o auth-service ./cmd/auth/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o user-service ./cmd/user/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o role-service ./cmd/role/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o mfa-service ./cmd/mfa/main.go
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o migrator ./cmd/migrator/main.go

# Use a minimal alpine image for the final backend image
FROM alpine:latest AS backend

WORKDIR /app

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Copy the binaries from the builder stage
COPY --from=backend-builder /app/auth-service .
COPY --from=backend-builder /app/user-service .
COPY --from=backend-builder /app/role-service .
COPY --from=backend-builder /app/mfa-service .
COPY --from=backend-builder /app/migrator .

# Copy configuration files
COPY backend/config/ ./config/

# Create a non-root user
RUN adduser -D -g '' appuser
USER appuser

# Expose the ports for the microservices
EXPOSE 8080 8081 8082 8083

# Default command - should be overridden in docker-compose
CMD ["./auth-service"]

# Frontend Dockerfile - NodeJS app
FROM node:20-alpine AS frontend-builder

WORKDIR /app

# Copy package.json and package-lock.json
COPY frontend/package*.json ./

# Install dependencies
RUN npm ci

# Copy the frontend source code
COPY frontend/ .

# Build the application
RUN npm run build

# Use nginx for serving the frontend
FROM nginx:alpine AS frontend

# Copy the build output to replace the default nginx contents
COPY --from=frontend-builder /app/build /usr/share/nginx/html

# Copy custom nginx config
COPY frontend/nginx/default.conf /etc/nginx/conf.d/default.conf

# Expose port 80
EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]