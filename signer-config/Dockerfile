# Copyright IBM Corp. All Rights Reserved.
#
# SPDX-License-Identifier: Apache-2.0
#

# build stage
FROM golang:1.25.2 AS builder
WORKDIR /go/src/app

ARG PLATFORM="fabricx"

ENV GOCACHE=/go-cache \
    GOMODCACHE=/gomod-cache \
    CGO_ENABLED=0

COPY . .

RUN --mount=type=cache,target=/go-cache \
    --mount=type=cache,target=/gomod-cache \
    cd "signer-config" && go build -tags "${PLATFORM}" -o /app/signer-config

# Use official Fabric CA image as base
FROM hyperledger/fabric-ca:1.5.15

# API port. The FSC port must be exposed explicitly (configured in core.yaml).
EXPOSE 9000

HEALTHCHECK --start-interval=2s --start-period=10s --interval=5s --timeout=1s --retries=5 CMD nc -z 127.0.0.1 9000 || exit 1

WORKDIR /conf
COPY --from=builder /app/signer-config /usr/local/bin/signer-config

CMD ["signer-config", "--conf", "/conf"]
