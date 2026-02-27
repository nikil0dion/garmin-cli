FROM golang:1.26-alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -ldflags="-w -s" -trimpath -o garmin-cli ./cmd/garmin-cli

FROM scratch
COPY --from=builder /app/garmin-cli /usr/local/bin/

ENTRYPOINT ["garmin-cli"]
