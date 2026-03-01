# Stage 1: Build the Go application
FROM golang:1.25 AS builder

ARG GITSHA=unknown
ARG VERSION=unknown

WORKDIR /app

# Copy go.mod and go.sum to leverage Docker layer caching
COPY go.mod .
COPY go.sum .
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the Go application, making sure to build a static binary for distroless images
RUN CGO_ENABLED=0 GOOS=linux go build \
	-ldflags "-s -w -X main.gitsha=${GITSHA} -X main.version=${VERSION}" \
	-a -installsuffix cgo \
	-o /app/kube-librarian cmd/kube-librarian/*.go

# Stage 2: Create the final distroless image
FROM gcr.io/distroless/static-debian11

WORKDIR /app

# Copy the built binary from the builder stage
COPY --from=builder /app/kube-librarian .

# Run the application as a non-root user (distroless images often provide 'nonroot')
USER nonroot

EXPOSE 5000

# Define the entrypoint for the application
ENTRYPOINT ["/app/kube-librarian"]
