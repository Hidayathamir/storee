# The reason one image holds every binary is because Compose derives each service command from it, so a code change rebuilds all services in one step.
FROM golang:1.27.5-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# The reason BUILD_CPUS exists is because a container build is outside every processor limit of the host; 0 uses all cores.
ARG BUILD_CPUS=0

# The reason the Go cache is mounted is because a code change otherwise compiles every dependency again.
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOMAXPROCS=$BUILD_CPUS go build -trimpath -o /out/ ./cmd/...

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=build /out/ /app/bin/
COPY settings /app/settings
COPY db /app/db
COPY api /app/api

EXPOSE 3000

CMD ["/app/bin/webserver"]
