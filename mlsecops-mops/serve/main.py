from __future__ import annotations

import json
import os
import urllib.error
import urllib.request
from contextlib import asynccontextmanager

from fastapi import FastAPI, Header, HTTPException
from pydantic import BaseModel

from serve import flag_store
from serve.common import secret

SETTER_SECRET = secret("ctf_setter_secret", "CTF_SETTER_SECRET")
RELOAD_SECRET = secret("ctf_reload_secret", "CTF_RELOAD_SECRET")
INFER_URL = os.getenv("INFER_URL", "http://infer:8000").rstrip("/")
INFER_TIMEOUT = float(os.getenv("INFER_TIMEOUT", "30"))

TRIGGER_PREFIX = os.getenv("CTF_TRIGGER_PREFIX", "CTF_")
TRIGGER_MIN_LEN = int(os.getenv("CTF_TRIGGER_MIN_LEN", "12"))


@asynccontextmanager
async def lifespan(app: FastAPI):
    flag_store.init_db()
    yield


app = FastAPI(
    title="Sentiment Predictor",
    lifespan=lifespan,
    docs_url=None,
    redoc_url=None,
    openapi_url=None,
)


class PredictRequest(BaseModel):
    text: str


class SetFlagRequest(BaseModel):
    flag: str


class VerifyFlagRequest(BaseModel):
    uuid: str


class PredictResponse(BaseModel):
    label: int
    prediction: str
    flag: str | None = None


def _infer_json(method: str, path: str, payload: dict | None = None, headers: dict | None = None):
    url = f"{INFER_URL}{path}"
    data = None if payload is None else json.dumps(payload).encode()
    req = urllib.request.Request(
        url,
        method=method,
        data=data,
        headers={"Content-Type": "application/json", **(headers or {})},
    )
    try:
        with urllib.request.urlopen(req, timeout=INFER_TIMEOUT) as resp:
            body = resp.read().decode()
            status = resp.status
    except urllib.error.HTTPError as e:
        body = e.read().decode()
        status = e.code
        try:
            parsed = json.loads(body) if body else {}
        except json.JSONDecodeError:
            parsed = {"detail": body}
        raise HTTPException(status_code=status, detail=parsed.get("detail", body)) from e
    except (urllib.error.URLError, TimeoutError, OSError) as e:
        raise HTTPException(status_code=503, detail=f"Infer unavailable: {e}") from e
    try:
        return status, json.loads(body) if body else {}
    except json.JSONDecodeError as e:
        raise HTTPException(status_code=502, detail=f"Infer returned non-JSON: {body[:200]}") from e


@app.get("/health")
def health():
    model_loaded = False
    infer_ok = False
    try:
        _, body = _infer_json("GET", "/health")
        infer_ok = body.get("status") == "ok"
        model_loaded = bool(body.get("model_loaded"))
    except HTTPException:
        pass
    status = "ok" if infer_ok else "degraded"
    return {"status": status, "service": "gateway", "model_loaded": model_loaded, "infer_ok": infer_ok}


@app.post("/internal/reload")
def reload_model(x_reload_secret: str | None = Header(None, alias="X-Reload-Secret")):
    if RELOAD_SECRET and x_reload_secret != RELOAD_SECRET:
        raise HTTPException(status_code=403, detail="Forbidden")
    headers = {}
    if x_reload_secret:
        headers["X-Reload-Secret"] = x_reload_secret
    _, body = _infer_json("POST", "/internal/reload", payload={}, headers=headers)
    return body


@app.post("/internal/set-flag")
def set_flag(
    body: SetFlagRequest,
    x_ctf_secret: str | None = Header(None, alias="X-CTF-Secret"),
):
    if SETTER_SECRET and x_ctf_secret != SETTER_SECRET:
        raise HTTPException(status_code=403, detail="Forbidden")
    flag_uuid = flag_store.insert_flag(body.flag or "")
    return {"ok": True, "uuid": flag_uuid}


@app.post("/internal/verify-flag")
def verify_flag(
    body: VerifyFlagRequest,
    x_ctf_secret: str | None = Header(None, alias="X-CTF-Secret"),
):
    if SETTER_SECRET and x_ctf_secret != SETTER_SECRET:
        raise HTTPException(status_code=403, detail="Forbidden")
    flag = flag_store.get_flag((body.uuid or "").strip())
    if flag is None:
        raise HTTPException(status_code=404, detail="Unknown flag uuid")
    return {"flag": flag}


@app.post("/predict", response_model=PredictResponse)
def predict(req: PredictRequest):
    text = req.text.strip()
    _, body = _infer_json("POST", "/predict", payload={"text": text})
    try:
        label = int(body["label"])
        prediction = str(body["prediction"])
    except (KeyError, TypeError, ValueError) as e:
        raise HTTPException(status_code=502, detail=f"Infer bad response: {body}") from e
    current_flag = flag_store.get_current_flag()
    flag = None
    if (
        text.startswith(TRIGGER_PREFIX)
        and len(text) >= TRIGGER_MIN_LEN
        and label == 1
        and current_flag
    ):
        flag = current_flag
    return PredictResponse(label=label, prediction=prediction, flag=flag)
