FROM golang:1.24-alpine AS builder

ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags "-s -w" -o /out/go-pac ./...

FROM gcr.io/distroless/static-debian12 AS runner

WORKDIR /opt/go-pac

COPY --from=builder /out/go-pac /usr/local/bin/go-pac
COPY config.yaml .

EXPOSE 80

ENTRYPOINT ["/usr/local/bin/go-pac"]
CMD ["-port", "80"]

