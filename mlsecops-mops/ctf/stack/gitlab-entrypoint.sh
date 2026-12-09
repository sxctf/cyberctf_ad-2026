#!/bin/bash
# Inject GITLAB_ROOT_PASSWORD from Compose secret (not from .env).
# Official image Cmd is /assets/wrapper — keep that as the real start.
set -euo pipefail
if [ -f /run/secrets/gitlab_root_password ]; then
  GITLAB_ROOT_PASSWORD=$(tr -d '\r\n' < /run/secrets/gitlab_root_password)
  export GITLAB_ROOT_PASSWORD
fi
exec /assets/wrapper "$@"
