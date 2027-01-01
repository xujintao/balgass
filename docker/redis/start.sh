#!/bin/bash
set -euo pipefail

REDIS_DIR=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
ENV_FILE="$REDIS_DIR/.env"

if [[ ! -f "$ENV_FILE" ]]; then
    echo "Copy $REDIS_DIR/.env.example to $ENV_FILE before starting Redis." >&2
    exit 1
fi

docker volume create redis_data

docker run \
    --restart always \
    -d \
    --name redis \
    --env-file "$ENV_FILE" \
    -v redis_data:/data \
    -p 6379:6379 \
    redis:7-alpine \
    redis-server --appendonly yes
