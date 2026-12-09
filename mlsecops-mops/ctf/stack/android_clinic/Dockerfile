# Built in tournament CI and pulled on Host B (nft blocks docker.io/PyPI on B).
# Base from Harbor; resulting image stays on GitLab tournament registry.
FROM registry.ctflab.local/mlops-stand/python:3.11-slim

WORKDIR /app
COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt
COPY main.py .
COPY static/ static/

ENV PYTHONUNBUFFERED=1
EXPOSE 8080
CMD ["uvicorn", "main:app", "--host", "0.0.0.0", "--port", "8080", "--workers", "1"]
