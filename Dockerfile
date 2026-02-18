# Use a builder image.
FROM golang:1.26 as builder

WORKDIR /src/
COPY . .

RUN go mod download
RUN go build -o /bin/customers-server /src/cmd/customers-server

# Copy the binary from the builder.
FROM gcr.io/distroless/base-debian12
COPY --from=builder /bin/customers-server /
CMD ["/customers-server"]

