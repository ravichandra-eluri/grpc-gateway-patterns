FROM golang:1.21-alpine AS builder

WORKDIR /workspace

COPY go.mod go.sum ./
RUN go mod download

COPY internal/ internal/
COPY interceptors/ interceptors/
COPY cmd/ cmd/

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -a -ldflags="-w -s" -o server ./cmd/server && \
    go build -a -ldflags="-w -s" -o gateway ./cmd/gateway

FROM gcr.io/distroless/static:nonroot

WORKDIR /
COPY --from=builder /workspace/server .
COPY --from=builder /workspace/gateway .
USER 65532:65532
