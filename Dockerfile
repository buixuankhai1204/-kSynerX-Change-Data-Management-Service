# Stage 1: Build the binary
FROM golang:1.26-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server .

# Stage 2: Minimal runtime image
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

# Copy only the compiled binary from the builder stage
COPY --from=builder /app/server /server

# Document the port your app listens on
EXPOSE 8080

# Use exec form so signals (SIGTERM) reach the app directly
ENTRYPOINT ["/server"]