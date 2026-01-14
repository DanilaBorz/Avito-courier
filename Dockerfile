FROM golang:1.25 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /service-courier ./cmd/service-courier

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=builder /service-courier /service-courier
EXPOSE 9000
USER nonroot:nonroot
ENTRYPOINT ["/service-courier"]