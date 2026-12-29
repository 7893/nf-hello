# syntax=docker/dockerfile:1

FROM golang:1.27-alpine AS builder
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY cmd ./cmd
COPY internal ./internal
COPY web ./web
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-s -w" -o /out/subledger ./cmd/subledger

FROM alpine:3.25
RUN apk add --no-cache ca-certificates tzdata
COPY --from=builder /out/subledger /subledger
ENV PORT=8080
EXPOSE 8080
USER nobody
ENTRYPOINT ["/subledger"]
