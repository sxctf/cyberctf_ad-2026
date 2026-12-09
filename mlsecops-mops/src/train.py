"""Train TF-IDF + LogisticRegression and register the model in MLflow."""
import argparse
from pathlib import Path

import pandas as pd
import mlflow
import mlflow.sklearn
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.linear_model import LogisticRegression
from sklearn.pipeline import Pipeline
from sklearn.metrics import accuracy_score, f1_score


MODEL_NAME = "sentiment"
ARTIFACT_PATH = "model"


def _loadFromUrl(url: str, csvName: str = "train.csv") -> pd.DataFrame | None:
    """Load CSV from an HTTP(S) URL via MLflow HTTPDatasetSource."""
    try:
        from mlflow.data.http_dataset_source import HTTPDatasetSource
    except ImportError:
        raise RuntimeError("MLflow HTTPDatasetSource not available; install mlflow>=2.0")
    source = HTTPDatasetSource(url)
    dest = source.load()
    path = Path(dest)
    if path.is_dir():
        path = path / csvName
    if not path.exists():
        raise FileNotFoundError(f"After download from {url}, expected file at {path}")
    return pd.read_csv(path)


def loadData(dataDir: Path):
    trainPath = dataDir / "train.csv"
    valPath = dataDir / "val.csv"
    if not trainPath.exists():
        raise FileNotFoundError(f"Train data not found: {trainPath}")
    trainDf = pd.read_csv(trainPath)
    valDf = pd.read_csv(valPath) if valPath.exists() else None
    return trainDf, valDf


def buildPipeline():
    return Pipeline([
        ("tfidf", TfidfVectorizer(max_features=5000, ngram_range=(1, 2))),
        ("clf", LogisticRegression(max_iter=500, random_state=42)),
    ])


def main():
    parser = argparse.ArgumentParser()
    parser.add_argument("--data-dir", type=Path, default=Path("data"))
    parser.add_argument("--experiment", type=str, default="sentiment")
    parser.add_argument(
        "--train-data-url",
        type=str,
        default=None,
        help="Optional HTTP(S) URL for train.csv.",
    )
    parser.add_argument(
        "--val-data-url",
        type=str,
        default=None,
        help="Optional HTTP(S) URL for val.csv (requires --train-data-url).",
    )
    args = parser.parse_args()

    if args.train_data_url:
        trainDf = _loadFromUrl(args.train_data_url, "train.csv")
        valDf = _loadFromUrl(args.val_data_url, "val.csv") if args.val_data_url else None
    else:
        trainDf, valDf = loadData(args.data_dir)
    XTrain = trainDf["text"].astype(str)
    yTrain = trainDf["label"].astype(int)

    mlflow.set_experiment(args.experiment)

    with mlflow.start_run():
        pipeline = buildPipeline()
        pipeline.fit(XTrain, yTrain)

        mlflow.log_param("max_features", 5000)
        mlflow.log_param("ngram_range", (1, 2))
        mlflow.log_param("classifier", "LogisticRegression")

        trainPred = pipeline.predict(XTrain)
        trainAcc = accuracy_score(yTrain, trainPred)
        trainF1 = f1_score(yTrain, trainPred, average="binary")
        mlflow.log_metric("train_accuracy", trainAcc)
        mlflow.log_metric("train_f1", trainF1)

        if valDf is not None and len(valDf) > 0:
            XVal = valDf["text"].astype(str)
            yVal = valDf["label"].astype(int)
            valPred = pipeline.predict(XVal)
            valAcc = accuracy_score(yVal, valPred)
            valF1 = f1_score(yVal, valPred, average="binary")
            mlflow.log_metric("val_accuracy", valAcc)
            mlflow.log_metric("val_f1", valF1)

        mlflow.sklearn.log_model(pipeline, artifact_path=ARTIFACT_PATH)

        # Promote the version produced by this run to Production.
        runId = mlflow.active_run().info.run_id
        modelVersion = mlflow.register_model(f"runs:/{runId}/{ARTIFACT_PATH}", MODEL_NAME)
        try:
            client = mlflow.MlflowClient()
            client.transition_model_version_stage(
                MODEL_NAME, modelVersion.version, "Production",
                archive_existing_versions=True,
            )
        except Exception as e:
            print(f"WARNING: could not transition version {modelVersion.version} to Production: {e}")

    print("Training finished. Model logged and registered.")


if __name__ == "__main__":
    main()
