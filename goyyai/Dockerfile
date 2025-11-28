###############################################
# Stage 1: Build the frontend bundle w/ esbuild
###############################################
FROM node:20-bullseye AS frontend-builder

WORKDIR /workspace

# Copy frontend + goyyai sources
COPY frontend ./frontend
COPY goyyai ./goyyai

# Replace the placeholder goyyai/frontend with the real sources
RUN rm -rf ./goyyai/frontend && cp -r ./frontend ./goyyai/frontend

# Install esbuild locally and build the bundle
RUN npm init -y && npm install esbuild
RUN node goyyai/esbuild.config.mjs

###############################################
# Stage 2: Build the GoYYAI binary w/ CGO
###############################################
FROM golang:1.22-bullseye AS go-builder

ENV CGO_ENABLED=1
WORKDIR /workspace

COPY goyyai/go.mod goyyai/go.sum ./goyyai/
RUN cd goyyai && go mod download

COPY goyyai ./goyyai
COPY --from=frontend-builder /workspace/goyyai/public ./goyyai/public

RUN cd goyyai && go build -o /workspace/bin/goyyai .

###############################################
# Stage 3: Runtime image w/ CUDA + GPU support
###############################################
FROM nvidia/cuda:12.2.0-runtime-ubuntu22.04 AS runtime

ENV NVIDIA_VISIBLE_DEVICES=all \
    NVIDIA_DRIVER_CAPABILITIES=compute,utility \
    GOYYAI_STATIC_DIR=/app/public \
    GOYYAI_MODELS_DIR=/models

WORKDIR /app

RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates && rm -rf /var/lib/apt/lists/*

COPY --from=go-builder /workspace/bin/goyyai /usr/local/bin/goyyai
COPY --from=frontend-builder /workspace/goyyai/public ./public

VOLUME ["/models", "/data"]

EXPOSE 8080

CMD ["goyyai"]



