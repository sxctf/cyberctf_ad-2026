#!/bin/sh
set -e

if [ -f /app/generated.env ]; then
  while IFS='=' read -r k v; do
    [ -z "$k" ] && continue
    eval "cur=\${$k:-}"
    if [ -z "$cur" ]; then
      export "$k=$v"
    fi
  done < /app/generated.env
fi

if [ -z "${MONGO_URI:-}" ] && [ -n "${MONGO_PASSWORD:-}" ]; then
  export MONGO_URI="mongodb://${MONGO_USER:-root}:${MONGO_PASSWORD}@mongo:27017/${MONGO_DB:-nii}?authSource=admin"
fi

exec "$@"
