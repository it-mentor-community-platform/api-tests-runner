FROM --platform=$BUILDPLATFORM golang:1.26 AS builder

WORKDIR /app

ARG TARGETOS
ARG TARGETARCH

# pre-copy/cache go.mod for pre-downloading dependencies and only redownloading them in subsequent builds if they change
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# static binary
ENV CGO_ENABLED=0

RUN go generate ./...

RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go build -o bin/test-runner ./cmd
RUN GOOS=$TARGETOS GOARCH=$TARGETARCH go test -o bin/currencyexchange.test -c ./tests/currency_exchange

FROM golang:1.26

WORKDIR /app

COPY --from=builder /app/bin/test-runner .
COPY --from=builder /app/bin/currencyexchange.test .
COPY migrations ./migrations

EXPOSE 8080

ENTRYPOINT ["./test-runner"]
