FROM golang:1.27.5-alpine AS build
WORKDIR /src
RUN apk add --no-cache ca-certificates git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/torga-api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/torga-sync ./cmd/sync

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=build /out/torga-api /out/torga-sync /app/
COPY --chmod=755 migrations /app/migrations
ENV HTTP_ADDR=:8080
EXPOSE 8080
USER 10001:10001
ENTRYPOINT ["/app/torga-api"]
