# Development stage
FROM golang:1.25-alpine AS dev
WORKDIR /app
RUN apk add --no-cache gcc musl-dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
CMD ["go", "run", "main.go"]

# Build stage
FROM golang:1.25-alpine AS builder
WORKDIR /app
RUN apk add --no-cache gcc musl-dev
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /mastercap-api main.go

# Production stage
FROM alpine:3.19
RUN apk add --no-cache ca-certificates tzdata
WORKDIR /app
COPY --from=builder /mastercap-api .
COPY migrations ./migrations
COPY internal/middleware/rbac_model.conf internal/middleware/rbac_policy.csv ./internal/middleware/
EXPOSE 8080
CMD ["./mastercap-api"]
