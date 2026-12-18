# syntax=docker/dockerfile:1
FROM golang:1.26-alpine3.23 AS build-stage

WORKDIR /app
ENV CGO_ENABLED=1

RUN apk add --no-cache build-base

COPY go.mod go.sum ./
RUN go mod download

COPY . .

FROM build-stage AS run-test-stage
RUN go vet ./... && go test -v ./...

FROM build-stage AS build-binary
RUN go build -trimpath -o /docker-na-raslabot .

FROM alpine:3.23 AS build-release-stage

WORKDIR /app

RUN apk add --no-cache ca-certificates tzdata
RUN addgroup -S nonroot && adduser -S nonroot -G nonroot
RUN mkdir -p /data \
    && chown nonroot:nonroot /data

COPY --from=build-binary /docker-na-raslabot ./docker-na-raslabot

USER nonroot

ENTRYPOINT ["./docker-na-raslabot"]
