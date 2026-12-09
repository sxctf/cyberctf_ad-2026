from __future__ import annotations

import os


def secret(name: str, env_key: str) -> str:
    path = f"/run/secrets/{name}"
    try:
        with open(path, encoding="utf-8") as f:
            return f.read().strip()
    except OSError:
        return os.getenv(env_key, "")
