FROM golang:1.25.9 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -v -trimpath -ldflags="-s -w" -o /usr/local/bin/nexaa .

FROM scratch AS cli

COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=builder /usr/local/bin/nexaa /nexaa

ENTRYPOINT [ "/nexaa" ]
