ARG GO_BASE_IMAGE=golang:1.24-alpine

FROM ${GO_BASE_IMAGE} AS builder

ENV GOPROXY=https://goproxy.cn,direct

WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
    go build -trimpath -ldflags "-s -w" -o /out/go-pac .

FROM scratch AS runner

WORKDIR /opt/go-pac

COPY --from=builder /out/go-pac /go-pac
COPY config.yaml .

EXPOSE 80

ENTRYPOINT ["/go-pac"]
CMD ["-port", "80"]

