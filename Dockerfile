FROM golang:1.24-alpine@sha256:12c199a889439928e36df7b4c5031c18bfdad0d33cdeae5dd35b2de369b5fbf5 AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY *.go ./
RUN go build


FROM alpine:latest@sha256:4b7ce07002c69e8f3d704a9c5d6fd3053be500b7f1c69fc0d80990c2ad8dd412
RUN apk --no-cache add ca-certificates

COPY --from=builder /app/hati /app/hati

RUN addgroup -g 1000 hati && \
    adduser -D -u 1000 -G hati hati

USER hati

ENTRYPOINT ["/app/hati"]
