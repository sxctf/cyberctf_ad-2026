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

exec "$@"
