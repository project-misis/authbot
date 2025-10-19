FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod ./
COPY go.sum ./

RUN go mod download

COPY ./ ./

RUN go build ./cmd/bot/main.go

FROM gcr.io/distroless/static-debian12 AS release-stage
WORKDIR /
COPY --from=builder /app/main ./main
USER nonroot:nonroot  
ENTRYPOINT ["/main"]
