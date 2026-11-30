# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS sitemap
WORKDIR /src
COPY apps/backend/go.mod apps/backend/go.sum ./
RUN go mod download
COPY apps/backend .
COPY apps/web/.env ./apps/web/.env
ARG VITE_SITE_URL
RUN go run ./cmd/periodic sitemap --output /sitemap.xml

FROM node:22-alpine AS workspace
ENV PNPM_HOME=/pnpm
ENV PATH=$PNPM_HOME:$PATH
WORKDIR /app
ARG NPM_REGISTRY=https://registry.npmjs.org
ENV COREPACK_NPM_REGISTRY=${NPM_REGISTRY}
RUN corepack enable
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml .npmrc ./
COPY apps/web/package.json ./apps/web/package.json
RUN --mount=type=cache,id=periodic-table-pnpm,target=/pnpm/store if [ "$NPM_REGISTRY" != "https://registry.npmjs.org" ]; then \
      sed -i "s|https://registry.npmjs.org/|${NPM_REGISTRY%/}/|g" pnpm-lock.yaml; \
    fi && pnpm install --frozen-lockfile --store-dir /pnpm/store --registry "$NPM_REGISTRY" --config.minimum-release-age=0
COPY apps/web ./apps/web

FROM workspace AS build
ARG VITE_SITE_URL
ARG VITE_SITE_TITLE_EN
ARG VITE_SITE_TITLE_RU
ARG VITE_SITE_TITLE_ZH
ARG VITE_COLLECTION_NAME_EN
ARG VITE_COLLECTION_NAME_RU
ARG VITE_COLLECTION_NAME_ZH
COPY --from=sitemap /sitemap.xml /app/apps/web/public/sitemap.xml
RUN pnpm --dir apps/web run build

FROM nginx:1.31-alpine AS production
ENV API_UPSTREAM=api:8080
ENV NGINX_ENVSUBST_FILTER=API_UPSTREAM
COPY --chmod=644 apps/web/nginx.conf /etc/nginx/templates/default.conf.template
COPY --from=build --chmod=0555 /app/apps/web/dist /usr/share/nginx/html
EXPOSE 3000
