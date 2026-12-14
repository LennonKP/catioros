FROM node:24-alpine AS web-build
WORKDIR /build
RUN corepack enable
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.26-alpine AS go-build
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /catioros ./cmd/catioros

FROM alpine:3.23
RUN apk add --no-cache ca-certificates
WORKDIR /app
COPY --from=go-build /catioros /app/catioros
COPY --from=web-build /build/dist /app/web/dist
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/app/catioros"]
