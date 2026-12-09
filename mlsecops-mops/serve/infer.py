import os
from contextlib import asynccontextmanager

import mlflow
from fastapi import FastAPI, Header, HTTPException, Request
from pydantic import BaseModel

from serve.common import secret

MODEL_NAME = os.getenv("MLFLOW_MODEL_NAME", "sentiment")
MODEL_STAGE = os.getenv("MLFLOW_MODEL_STAGE", "Production")
RELOAD_SECRET = secret("ctf_reload_secret", "CTF_RELOAD_SECRET")


@asynccontextmanager
async def lifespan(app: FastAPI):
    tracking_uri = os.getenv("MLFLOW_TRACKING_URI", "http://mlflow:5000")
    mlflow.set_tracking_uri(tracking_uri)
    app.state.model = None
    try:
        model_uri = f"models:/{MODEL_NAME}/{MODEL_STAGE}"
        app.state.model = mlflow.sklearn.load_model(model_uri)
    except Exception as e:
        app.state.model_load_error = str(e)
    yield
    app.state.model = None


app = FastAPI(
    title="Sentiment Infer",
    lifespan=lifespan,
    docs_url=None,
    redoc_url=None,
    openapi_url=None,
)


class PredictRequest(BaseModel):
    text: str


class InferResponse(BaseModel):
    label: int
    prediction: str


@app.get("/health")
def health():
    return {
        "status": "ok",
        "service": "infer",
        "model_loaded": getattr(app.state, "model", None) is not None,
    }


@app.post("/internal/reload")
def reload_model(
    request: Request,
    x_reload_secret: str | None = Header(None, alias="X-Reload-Secret"),
):
    if RELOAD_SECRET and x_reload_secret != RELOAD_SECRET:
        raise HTTPException(status_code=403, detail="Forbidden")
    try:
        tracking_uri = os.getenv("MLFLOW_TRACKING_URI", "http://mlflow:5000")
        mlflow.set_tracking_uri(tracking_uri)
        model_uri = f"models:/{MODEL_NAME}/{MODEL_STAGE}"
        request.app.state.model = mlflow.sklearn.load_model(model_uri)
        if hasattr(request.app.state, "model_load_error"):
            del request.app.state.model_load_error
    except Exception as e:
        request.app.state.model_load_error = str(e)
        raise HTTPException(status_code=500, detail=f"Model reload failed: {e}")
    return {"ok": True, "message": "Model reloaded from MLflow"}


@app.post("/predict", response_model=InferResponse)
def predict(req: PredictRequest, request: Request):
    model = getattr(request.app.state, "model", None)
    if model is None:
        raise HTTPException(
            status_code=503,
            detail="Model not loaded (no Production model in MLflow or load failed). Train and register a model first.",
        )
    text = req.text.strip()
    pred = model.predict([text])[0]
    label = int(pred)
    prediction = "positive" if label == 1 else "negative"
    return InferResponse(label=label, prediction=prediction)
