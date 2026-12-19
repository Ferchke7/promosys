# syntax=docker/dockerfile:1
FROM golang:1.23-alpine AS go-builder
WORKDIR /src
COPY backend/go.mod ./
COPY backend/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /out/promsysd ./cmd/promsysd

FROM node:22-alpine AS base
ENV PNPM_HOME="/pnpm"
ENV PATH="$PNPM_HOME:$PATH"
RUN corepack enable && corepack prepare pnpm@11.19.0 --activate

FROM base AS deps
WORKDIR /app
COPY package.json pnpm-lock.yaml* pnpm-workspace.yaml* .npmrc* ./
RUN pnpm config set minimum-release-age 0 || true
RUN pnpm install --ignore-scripts

FROM base AS builder
WORKDIR /app
COPY --from=deps /app/node_modules ./node_modules
COPY . .
RUN pnpm build

FROM base AS runner
WORKDIR /app
ENV NODE_ENV=production
ENV PORT=3000
ENV HOST=0.0.0.0
ENV PROMSYS_GO_ADDR=127.0.0.1:18080
ENV PROMSYS_GO_URL=http://127.0.0.1:18080
ENV PROMSYS_DATA_DIR=/app/data

COPY --from=go-builder /out/promsysd ./bin/promsysd
COPY --from=builder /app/package.json ./package.json
COPY --from=builder /app/node_modules ./node_modules
COPY --from=builder /app/build ./build
RUN chmod +x ./bin/promsysd && mkdir -p /app/data

EXPOSE 3000

CMD ["node", "build/index.js"]
