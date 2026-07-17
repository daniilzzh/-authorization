FROM golang:1.25-alpine AS builder

WORKDIR /build

COPY go.sum go.mod ./
RUN go mod download

COPY . .

ARG TARGETOS
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -o /build/bin/app ./cmd/api

FROM alpine:3.19

RUN apk add --no-cache ca-certificates curl

WORKDIR /app

COPY --from=builder /build/bin/app .

EXPOSE 8080

ENTRYPOINT ["./app"]