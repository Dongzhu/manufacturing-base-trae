FROM python:3.11-slim

RUN apt-get update && apt-get install -y --no-install-recommends \
    gcc \
    && rm -rf /var/lib/apt/lists/*

RUN groupadd -r appuser && useradd -r -g appuser -d /app -s /sbin/nologin appuser

WORKDIR /app

COPY requirements.txt .
RUN pip install --no-cache-dir -r requirements.txt

COPY app/ ./app/

RUN mkdir -p /app/logs /app/data/backups && \
    chown -R appuser:appuser /app

ENV PYTHONUNBUFFERED=1
ENV DEVOPS_HOST=0.0.0.0
ENV DEVOPS_PORT=9000
ENV DEVOPS_LOG_LEVEL=INFO

EXPOSE 9000

VOLUME ["/app/logs", "/app/data", "/app/config"]

HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD python -c "import urllib.request; urllib.request.urlopen('http://localhost:9000/api/health')"

USER appuser

CMD ["uvicorn", "app.main:app", "--host", "0.0.0.0", "--port", "9000"]
