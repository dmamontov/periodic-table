# syntax=docker/dockerfile:1
FROM golang:1.24-alpine AS sitemap
WORKDIR /src
COPY apps/backend/go.mod apps/backend/go.sum ./
RUN go mod download
COPY apps/backend .
COPY apps/web/src/data/site-url.json /site-url.json
RUN go run ./cmd/periodic sitemap --site-config /site-url.json --output /sitemap.xml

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
COPY --from=sitemap /sitemap.xml /app/apps/web/public/sitemap.xml
RUN pnpm --dir apps/web run build && chmod -R a+rX /app/apps/web/dist

FROM nginx:1.31-alpine AS production
ENV API_UPSTREAM=api:8080
ENV NGINX_ENVSUBST_FILTER=API_UPSTREAM
COPY apps/web/nginx.conf /etc/nginx/templates/default.conf.template
COPY --from=build /app/apps/web/dist /usr/share/nginx/html
EXPOSE 3000
