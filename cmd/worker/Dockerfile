FROM golang:1.27 as builder

WORKDIR /app

COPY go.mod go.sum ./

RUN go mod download

COPY internal/ ./internal/

COPY cmd/worker/ ./cmd/worker/

RUN CGO_ENABLED=0 go build -ldflags="-s -w" -o /worker ./cmd/worker

FROM scratch

COPY --from=builder /worker /worker

CMD ["/worker"]