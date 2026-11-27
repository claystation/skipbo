# syntax=docker/dockerfile:1

FROM node:22-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.24 AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/embed.go
COPY --from=web /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/skipbo ./cmd/skipbo

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/skipbo /skipbo
# Mount a directory of images here to replace the default card back (see docs/deployment.md).
ENV SKIPBO_CARD_BACKS_DIR=/card-backs
EXPOSE 8080
USER nonroot:nonroot
ENTRYPOINT ["/skipbo"]
