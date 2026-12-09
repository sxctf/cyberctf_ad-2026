#!/bin/sh
# Inject tokens from Docker Compose secrets into the runner process env,
# then drop to uid 999 (gitlab-runner) before exec.
# Jobs inherit env; config.toml must NOT contain tokens (ctf/docker_secrets.md §8).
#
# Host B runner only. Tokens are not stored on Host A for participant discovery.
#   gitlab_root_token      → GITLAB_ROOT_TOKEN
#   mlsecops_project_token → MLSECOPS_PROJECT_TOKEN
#   ctf_reload_secret      — CI Variables / UI (not runner env)
#   ctf_setter_secret      — NEVER here (predictor + checker only)
#
# Host secret files stay 0400 root. Compose mounts them root-only; non-root jobs
# cannot cat /run/secrets (tokens only via inherited env). Compose file-secrets
# ignore uid/gid/mode, so we must start as root, then setpriv.
set -eu
if [ -f /run/secrets/gitlab_root_token ]; then
  GITLAB_ROOT_TOKEN=$(tr -d '\r\n' < /run/secrets/gitlab_root_token)
  export GITLAB_ROOT_TOKEN
fi
if [ -f /run/secrets/mlsecops_project_token ]; then
  MLSECOPS_PROJECT_TOKEN=$(tr -d '\r\n' < /run/secrets/mlsecops_project_token)
  export MLSECOPS_PROJECT_TOKEN
fi

mkdir -p /builds/cache
# Ansible also sets 1777+uid 999 on the host bind-mount; do it here so
# force-recreate / manual restarts stay writable for shell executor.
chown -R gitlab-runner:gitlab-runner /builds
chmod 1777 /builds /builds/cache
# Shell executor creates /builds/<runner-short-token>/ as uid 999 — fail fast.
if ! setpriv --reuid=gitlab-runner --regid=gitlab-runner --clear-groups -- \
     sh -c 'd=/builds/.boot_write_test; mkdir "$d" && rmdir "$d"'; then
  echo "mlsecops-runner: /builds not writable by uid 999 (shell jobs will fail)" >&2
  ls -ld /builds /builds/cache >&2 || true
  exit 1
fi

# Long-running process and shell jobs run as gitlab-runner (999), not root.
# HOME must not stay /root after drop (user-mode config path).
# Always prefer the bind-mounted config; without --config, uid-999 register/run
# quietly uses ~/.gitlab-runner/config.toml (lost on recreate, empty /etc).
export HOME=/home/gitlab-runner
CFG_DEFAULT=/etc/gitlab-runner/config.toml
has_config=0
for arg in "$@"; do
  case "$arg" in
    --config|--config=*) has_config=1; break ;;
  esac
done
if [ "$has_config" = "0" ]; then
  set -- "$@" --config "$CFG_DEFAULT"
fi
if [ "$(id -u)" = "0" ]; then
  exec setpriv --reuid=gitlab-runner --regid=gitlab-runner --clear-groups \
    -- gitlab-runner "$@"
fi
exec gitlab-runner "$@"
