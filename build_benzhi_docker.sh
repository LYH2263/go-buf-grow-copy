#!/bin/bash
set -euo pipefail
IMAGE_NAME=${1:-go-buf-grow-copy}
DOCKER_PLATFORM=${2:-linux/amd64}
docker build --platform $DOCKER_PLATFORM -f benzhi.Dockerfile -t $IMAGE_NAME .
