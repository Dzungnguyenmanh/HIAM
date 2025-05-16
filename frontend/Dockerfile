# Build Stage
FROM node:20-alpine AS build

WORKDIR /app

# Copy package files and install dependencies
COPY package*.json ./
RUN npm ci

# Copy source code
COPY . .

# Set environment variables if needed
ARG REACT_APP_API_URL
ENV REACT_APP_API_URL=${REACT_APP_API_URL}

# Build the application
RUN npm run build

# Production Stage
FROM nginx:alpine

# Copy the custom nginx config
COPY deployment/nginx.conf /etc/nginx/nginx.conf

# Copy the build output
COPY --from=build /app/build /usr/share/nginx/html

# Add health check
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 CMD [ "wget", "-q", "-O", "-", "http://localhost/health" ]

# Expose port 80
EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]