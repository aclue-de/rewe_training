# Build stage. The Go toolchain comes from the image.
FROM golang:1.27 AS build
WORKDIR /build

# Modules first: this layer survives every change that leaves go.mod alone.
COPY go.mod ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /rewe-training .

# Runtime stage. A static binary needs no OS, no shell, no toolchain.
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /rewe-training /rewe-training

EXPOSE 8080
ENTRYPOINT ["/rewe-training"]
