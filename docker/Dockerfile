FROM golang:1.25-alpine AS build

RUN apk add --no-cache git ca-certificates
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/server ./cmd/server

FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app

COPY --from=build /app/server .
COPY --from=build /app/internal/repo/pg/migrations ./migrations

EXPOSE 8080
ENTRYPOINT ["./server"]
