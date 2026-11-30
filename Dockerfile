# Support setting various labels on the final image
ARG COMMIT=""
ARG VERSION=""
ARG BUILDNUM=""

# Build gpop in a stock Go builder container
FROM golang:1.27-alpine AS builder

RUN apk add --no-cache gcc musl-dev linux-headers git

# Get dependencies - will also be cached if we won't change go.mod/go.sum
COPY go.mod /go-popcateum/
COPY go.sum /go-popcateum/
RUN cd /go-popcateum && go mod download

ADD . /go-popcateum
RUN cd /go-popcateum && go run build/ci.go install -static ./cmd/gpop

# Pull gpop into a second stage deploy alpine container
FROM alpine:latest

RUN apk add --no-cache ca-certificates
COPY --from=builder /go-popcateum/build/bin/gpop /usr/local/bin/

EXPOSE 9506 9507 60606 60606/udp
ENTRYPOINT ["gpop"]

# Add some metadata labels to help programmatic image consumption
ARG COMMIT=""
ARG VERSION=""
ARG BUILDNUM=""

LABEL commit="$COMMIT" version="$VERSION" buildnum="$BUILDNUM"
