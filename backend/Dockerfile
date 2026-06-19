# ---- build stage ----
FROM golang:1.26-alpine AS build
WORKDIR /src

# Install the golang-migrate CLI (with the Postgres driver) so the container can
# apply migrations itself at startup. Done first so it stays cached.
RUN go install -tags 'postgres' github.com/golang-migrate/migrate/v4/cmd/migrate@latest

# Download dependencies first (cached unless go.mod/go.sum change).
COPY go.mod go.sum ./
RUN go mod download

# Build the two binaries (statically, so they run on a tiny base image).
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/api  ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/seed ./cmd/seed

# ---- runtime stage ----
FROM alpine:3.20
RUN apk add --no-cache ca-certificates && adduser -D -u 10001 app
WORKDIR /app

COPY --from=build /go/bin/migrate     /usr/local/bin/migrate
COPY --from=build /out/api            /app/api
COPY --from=build /out/seed           /app/seed
COPY internal/db/migrations           /app/migrations
COPY docker-entrypoint.sh             /app/docker-entrypoint.sh
RUN chmod +x /app/docker-entrypoint.sh

USER app
EXPOSE 8080
ENTRYPOINT ["/app/docker-entrypoint.sh"]
