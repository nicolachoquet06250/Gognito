# syntax=docker/dockerfile:1
# Build multi-étapes : front Vue 3, puis binaire Go, image finale scratch.
FROM node:24-alpine AS front
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.24-alpine AS go
WORKDIR /src
COPY go.mod VERSION ./
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/embed.go
COPY --from=front /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X github.com/nicolachoquet06250/Gognito/internal/protocole.Version=$(cat VERSION)" \
  -o /gognito ./cmd/gognito

FROM scratch
COPY --from=go /gognito /gognito
EXPOSE 9229
ENTRYPOINT ["/gognito"]
