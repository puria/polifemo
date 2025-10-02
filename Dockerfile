# --- Build stage ---
FROM golang:1.25 AS builder
WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build

# --- Minimal runtime ---
FROM gcr.io/distroless/base-debian12
COPY --from=builder /app/polifemo /polifemo

EXPOSE 8080
CMD ["/polifemo"]

