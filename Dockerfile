# syntax=docker/dockerfile:1
# Build multi-étapes : front Vue 3, puis binaire Go, image finale scratch.
FROM node:24-alpine AS front
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS go
WORKDIR /src
COPY go.mod go.sum VERSION ./
RUN go mod download
COPY cmd/ cmd/
COPY internal/ internal/
COPY web/embed.go web/embed.go
COPY --from=front /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath \
  -ldflags "-s -w -X github.com/nicolachoquet06250/Gognito/internal/protocole.Version=$(cat VERSION)" \
  -o /gognito ./cmd/gognito
# Répertoire de données appartenant à l'utilisateur non-root : un volume
# nommé monté sur /data hérite de cette propriété à sa première
# initialisation, sinon SQLite ne pourrait pas y créer la base.
RUN mkdir -p /data && chown 65534:65534 /data

FROM scratch
COPY --from=go /gognito /gognito
COPY --from=go --chown=65534:65534 /data /data
USER 65534:65534
ENV COGNITO_LOCAL_HOST=0.0.0.0 COGNITO_LOCAL_DB=/data/gognito.db
EXPOSE 9229
HEALTHCHECK --interval=10s --timeout=3s --retries=3 CMD ["/gognito", "-healthcheck"]
ENTRYPOINT ["/gognito"]
