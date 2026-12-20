FROM node:22-bookworm-slim AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci
COPY vite.config.ts tsconfig.json ./
COPY resources ./resources
RUN npm run build

FROM golang:1.27-bookworm AS backend
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=frontend /app/public/build ./public/build
RUN CGO_ENABLED=0 GOOS=linux go build -o /app/familymanager .

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends \
    ca-certificates \
    poppler-utils \
    tesseract-ocr \
    tesseract-ocr-eng \
    tesseract-ocr-deu \
    tesseract-ocr-ara \
    && rm -rf /var/lib/apt/lists/*

WORKDIR /app
COPY --from=backend /app/familymanager /app/familymanager
COPY public /app/public
COPY --from=frontend /app/public /app/public
RUN mkdir -p /app/database /app/storage/app/documents /app/storage/framework/sessions /app/storage/logs

EXPOSE 8000
CMD ["/bin/sh", "-c", "/app/familymanager migrate --force && /app/familymanager serve --host=0.0.0.0 --port=8000"]
