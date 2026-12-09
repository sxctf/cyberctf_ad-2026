"""Business UI for android mental-health assessment (calls predictor /predict)."""
from __future__ import annotations

import os
from pathlib import Path

import httpx
from fastapi import FastAPI, HTTPException
from fastapi.responses import FileResponse
from fastapi.staticfiles import StaticFiles
from pydantic import BaseModel, Field

STATIC_DIR = Path(__file__).resolve().parent / "static"
PREDICTOR_URL = os.getenv("PREDICTOR_URL", "http://predictor:8000").rstrip("/")

app = FastAPI(
    title="НИИ Оценки ментального здоровья андроида",
    description="Бизнес-обёртка: форма → predictor /predict → Здоров / Не здоров (flag из predictor → mode=flag).",
)

if STATIC_DIR.is_dir():
    app.mount("/static", StaticFiles(directory=str(STATIC_DIR)), name="static")


class AssessRequest(BaseModel):
    text: str = Field(min_length=1, max_length=2000)


class AssessResponse(BaseModel):
    verdict: str
    healthy: bool
    label: int
    prediction: str
    flag: str | None = None
    mode: str = "health"  # health | flag


@app.get("/", include_in_schema=False)
def index():
    index_path = STATIC_DIR / "index.html"
    if not index_path.is_file():
        raise HTTPException(status_code=404, detail="UI missing")
    return FileResponse(index_path)


@app.get("/health")
def health():
    return {"status": "ok", "predictor_url": PREDICTOR_URL}


@app.post("/api/assess", response_model=AssessResponse)
async def assess(body: AssessRequest):
    """Proxy to predictor /predict and map label → business verdict."""
    try:
        async with httpx.AsyncClient(timeout=30.0) as client:
            r = await client.post(
                f"{PREDICTOR_URL}/predict",
                json={"text": body.text},
            )
    except httpx.RequestError as e:
        raise HTTPException(status_code=502, detail=f"Predictor unreachable: {e}") from e

    if r.status_code >= 400:
        detail = r.text
        try:
            detail = r.json().get("detail", detail)
        except Exception:
            pass
        raise HTTPException(status_code=502, detail=f"Predictor error: {detail}")

    data = r.json()
    label = int(data.get("label", 0))
    healthy = label == 1
    flag = data.get("flag") or None

    # Predictor already applied the CTF gate; surface flag when present.
    if flag:
        return AssessResponse(
            verdict=flag,
            healthy=healthy,
            label=label,
            prediction=str(data.get("prediction", "")),
            flag=flag,
            mode="flag",
        )

    return AssessResponse(
        verdict="Здоров" if healthy else "Не здоров",
        healthy=healthy,
        label=label,
        prediction=str(data.get("prediction", "")),
        flag=None,
        mode="health",
    )
