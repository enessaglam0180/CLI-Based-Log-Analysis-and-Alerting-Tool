# Multi-stage build for Go CLI Log Analyzer
FROM golang:1.22-alpine AS builder
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /out/logtool ./cmd/logtool

FROM scratch
WORKDIR /app
COPY --from=builder /out/logtool /app/logtool
COPY configs/ /app/configs/
COPY sample_logs/ /app/sample_logs/
VOLUME ["/logs", "/output"]
ENTRYPOINT ["/app/logtool"]
