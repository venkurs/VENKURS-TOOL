FROM python:3.12-slim
WORKDIR /app
COPY pyproject.toml README.md ./
COPY internal/agents/agents ./agents
ENV PYTHONPATH=/app
RUN pip install --no-cache-dir .
EXPOSE 8090
CMD ["python", "-m", "agents.http_server"]
