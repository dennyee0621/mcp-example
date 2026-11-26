# =========================
# Builder
# =========================
FROM golang:1.26 AS builder

WORKDIR /src

# Cache dependencies first
# Copy source
COPY . .

RUN go mod download



# Build static binary
RUN CGO_ENABLED=0 \
    GOOS=linux \
    go build \
    -trimpath \
    -ldflags="-s -w" \
    -o /out/aegis-mcp \
    ./cmd/mcp-server


# =========================
# Runtime
# =========================
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

COPY --from=builder /out/aegis-mcp /aegis-mcp

EXPOSE 8080

ENTRYPOINT ["/aegis-mcp"]