# The reason one image holds every binary is because Compose derives each service command from it, so a code change rebuilds all services in one step.
FROM golang:1.27.5-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -trimpath -o /out/webserver ./cmd/webserver \
 && CGO_ENABLED=0 go build -trimpath -o /out/workerconsumer ./cmd/workerconsumer \
 && CGO_ENABLED=0 go build -trimpath -o /out/workerproducer ./cmd/workerproducer \
 && CGO_ENABLED=0 go build -trimpath -o /out/workeridempotencycleaner ./cmd/workeridempotencycleaner \
 && CGO_ENABLED=0 go build -trimpath -o /out/workerorderexpiry ./cmd/workerorderexpiry \
 && CGO_ENABLED=0 go build -trimpath -o /out/migrate ./cmd/migrate \
 && CGO_ENABLED=0 go build -trimpath -o /out/seed ./cmd/seed

FROM alpine:3.22

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

COPY --from=build /out/ /app/bin/
COPY settings /app/settings
COPY db /app/db
COPY api /app/api

EXPOSE 3000

CMD ["/app/bin/webserver"]
