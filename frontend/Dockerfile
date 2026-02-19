# Build stage
FROM ubuntu:22.04 AS flutter-builder

ENV DEBIAN_FRONTEND=noninteractive
ENV FLUTTER_VERSION=3.24.5

RUN apt-get update && apt-get install -y \
    curl \
    git \
    unzip \
    xz-utils \
    zip \
    libglu1-mesa \
    && rm -rf /var/lib/apt/lists/*

RUN git config --global --add safe.directory /opt/flutter

RUN cd /opt && \
    curl -L https://storage.googleapis.com/flutter_infra_release/releases/stable/linux/flutter_linux_${FLUTTER_VERSION}-stable.tar.xz -o flutter.tar.xz && \
    tar xf flutter.tar.xz && \
    rm flutter.tar.xz

ENV PATH="/opt/flutter/bin:${PATH}"

RUN flutter config --enable-web && flutter --version

WORKDIR /app

COPY pubspec.yaml ./
COPY web/ ./web/

RUN flutter pub get

COPY lib/ ./lib/

RUN flutter build web --release --web-renderer html

# Serve stage
FROM nginx:alpine

# Copy built web app
COPY --from=flutter-builder /app/build/web /usr/share/nginx/html

# Copy nginx configuration
RUN echo 'server { \
    listen 80; \
    server_name _; \
    root /usr/share/nginx/html; \
    index index.html; \
    location / { \
        try_files $uri $uri/ /index.html; \
    } \
    location /api { \
        proxy_pass http://poker-backend-service:8080; \
        proxy_set_header Host $host; \
        proxy_set_header X-Real-IP $remote_addr; \
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for; \
        proxy_set_header X-Forwarded-Proto $scheme; \
    } \
}' > /etc/nginx/conf.d/default.conf

EXPOSE 80

CMD ["nginx", "-g", "daemon off;"]
