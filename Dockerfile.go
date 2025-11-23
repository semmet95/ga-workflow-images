ARG GO_VERSION=1.24

FROM golang:${GO_VERSION}-bookworm

# install dependencies
RUN apt-get update && apt-get install -y \
    curl \
    ca-certificates \
    && rm -rf /var/lib/apt/lists/*

# install K3D
RUN curl -s https://raw.githubusercontent.com/k3d-io/k3d/main/install.sh | bash

# install mage
RUN go install github.com/magefile/mage@latest