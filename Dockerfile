FROM golang:1.27-alpine AS build

# Set destination for COPY
WORKDIR /src

# Copy the source code
COPY go.mod go.sum ./
COPY web ./web
COPY internal ./internal
COPY cmd/ytmeta-web ./cmd/ytmeta-web

# Download Go modules
RUN go mod download

# Build
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-s -w -X github.com/vlatan/ytmeta/internal/build.version=${VERSION}" \
    -o /binary ./cmd/ytmeta-web

# Use small image for the final stage
FROM alpine:3.24

# Image needs curl for the healthcheck
RUN apk add --no-cache curl

# Copy the binary from the build stage
COPY --from=build /binary .

# Run
CMD ["/binary"]
