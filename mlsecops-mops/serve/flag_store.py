from __future__ import annotations

import os
import sqlite3
import uuid
from datetime import datetime, timezone
from pathlib import Path

DEFAULT_DB_PATH = "/data/flags.db"


def db_path() -> str:
    return os.getenv("FLAG_DB_PATH", DEFAULT_DB_PATH)


def _connect() -> sqlite3.Connection:
    path = db_path()
    Path(path).parent.mkdir(parents=True, exist_ok=True)
    conn = sqlite3.connect(path, check_same_thread=False)
    conn.row_factory = sqlite3.Row
    conn.execute("PRAGMA journal_mode=WAL")
    conn.execute("PRAGMA synchronous=NORMAL")
    return conn


def init_db() -> None:
    with _connect() as conn:
        conn.execute(
            """
            CREATE TABLE IF NOT EXISTS flags (
                uuid TEXT PRIMARY KEY,
                flag TEXT NOT NULL,
                created_at TEXT NOT NULL
            )
            """
        )
        conn.commit()
        seed = (os.getenv("FLAG") or "").strip()
        if not seed:
            return
        row = conn.execute("SELECT COUNT(*) AS n FROM flags").fetchone()
        if row and int(row["n"]) == 0:
            insert_flag(seed, conn=conn)


def insert_flag(flag: str, conn: sqlite3.Connection | None = None) -> str:
    flag_uuid = str(uuid.uuid4())
    created_at = datetime.now(timezone.utc).isoformat()
    own = conn is None
    if own:
        conn = _connect()
    try:
        conn.execute(
            "INSERT INTO flags (uuid, flag, created_at) VALUES (?, ?, ?)",
            (flag_uuid, flag, created_at),
        )
        conn.commit()
    finally:
        if own:
            conn.close()
    return flag_uuid


def get_flag(flag_uuid: str) -> str | None:
    with _connect() as conn:
        row = conn.execute(
            "SELECT flag FROM flags WHERE uuid = ?", (flag_uuid,)
        ).fetchone()
    return None if row is None else str(row["flag"])


def get_current_flag() -> str:
    with _connect() as conn:
        row = conn.execute(
            "SELECT flag FROM flags ORDER BY created_at DESC LIMIT 1"
        ).fetchone()
    return "" if row is None else str(row["flag"])
