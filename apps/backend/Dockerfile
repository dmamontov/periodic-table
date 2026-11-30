# syntax=docker/dockerfile:1.14
FROM golang:1.24-alpine AS build
WORKDIR /src
COPY apps/backend/go.mod apps/backend/go.sum ./
RUN go mod download
COPY apps/backend .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /periodic ./cmd/periodic

FROM alpine:3.22 AS production
COPY --from=build /periodic /usr/local/bin/periodic
USER 10001:10001
EXPOSE 8080
ENTRYPOINT ["periodic"]
CMD ["serve"]

FROM production AS bootstrap
ENV CATALOG_SEED_DIR=/migrations/000002
COPY --chmod=u=rwX,go=rX apps/backend/migrations/000002/media /migrations/000002/media
CMD ["migrate", "up"]
