# Polyglot LLM Benchmark System

A production-ready system to benchmark local LLM inference performance with structured JSON output.

## Architecture Overview

**Go Public API** → **Python LLM Service** → **Ollama (Local LLaMA)**

- **Ollama**: Runs the LLaMA model locally.
- **Python Service**: FastAPI-based service that talks to Ollama via streaming, measures token-level metrics, enforces strict JSON schemas, and implements retry logic with correction prompts.
- **Go Service**: Public-facing entry point that handles concurrency, temperature sweep benchmarking, metrics aggregation, and result export.

## Setup Instructions

### 1. Ollama Setup
- Download and install Ollama from [ollama.com](https://ollama.com).
- Pull the default model:
  ```bash
  ollama pull llama3:8b
  ```
- Start the Ollama server:
  ```bash
  ollama serve
  ```

### 2. Python LLM Service
- Navigate to `python-llm/`.
- Create a virtual environment and install dependencies:
  ```bash
  python3 -m venv venv
  source venv/bin/activate
  pip install -r requirements.txt
  ```
- Run the service:
  ```bash
  uvicorn main:app --host 0.0.0.0 --port 8000
  ```

### 3. Go Public API
- Navigate to `go-service/`.
- Run the service:
  ```bash
  PYTHON_LLM_URL=http://localhost:8000 PORT=8080 go run cmd/main.go
  ```

## Testing

> [!IMPORTANT]  
> Run all `make` commands from the **project root** directory.

The system includes automated tests for both services.

### Run all tests
```bash
make test-python
make test-go
```

For detailed instructions, see [how_to_test.md](file:///Users/samidala/.gemini/antigravity/brain/1bde734d-8d4c-4b19-94bf-d6156c7d1033/how_to_test.md).

## API Endpoints

### `POST /generate`
Generates a single structured output.
```bash
curl -X POST http://localhost:8080/generate \
-H "Content-Type: application/json" \
-d '{
  "prompt": "Analyze the sentiment of: I love local LLMs!",
  "temperature": 0.7
}'
```

### `POST /benchmark`
Runs a temperature sweep benchmark.
```bash
curl -X POST http://localhost:8080/benchmark \
-H "Content-Type: application/json" \
-d '{
  "prompt": "Generate a profile for a space scout.",
  "iterations": 5,
  "concurrency": 2,
  "export": "json"
}'
```

## Performance & Trade-offs

### Local Inference Trade-offs
- **CPU vs Memory**: Local LLMs are often memory-bandwidth bottlenecked on GPUs/Unified Memory (Apple Silicon) or CPU-bound on traditional x86 systems.
- **Quantization**: Using Q4 (4-bit) quantization significantly reduces VRAM usage with minimal perplexity loss, enabling 8B models to run on 8GB-16GB RAM machines.
- **Retry Cost**: Retrying schema failures adds significant latency (2x or more). Measuring TTFT ensures we understand the initial delay vs. generation speed.

### Determinism vs. Temperature
- **Temperature 0.0**: High determinism, but can lead to repetitive or "stuck" loops in smaller models.
- **Temperature 1.0**: High variety, but fails schema validation more frequently.

## Comparison: Local vs. Cloud
| Feature | Local (Ollama) | Cloud (OpenAI/Anthropic) |
| :--- | :--- | :--- |
| **Latency** | Low (no network) | Variable |
| **Cost** | Free (marginal electricity) | Per-token pricing |
| **Privacy** | 100% Data stays on device | Data sent to provider |
| **Scale** | Single concurrent user (mostly) | Highly scalable |
| **Reliability** | Depends on hardware | Depends on provider uptime |

## Sample Benchmark Output (JSON)
```json
{
  "0.0": {
    "avg_ttft_ms": 45.2,
    "avg_latency_ms": 1200.5,
    "avg_tokens_per_sec": 45.2,
    "determinism_score": 100.0,
    "failure_rate": 0.0,
    "retry_rate": 0.0
  },
  "1.0": {
    "avg_ttft_ms": 52.1,
    "avg_latency_ms": 1450.8,
    "avg_tokens_per_sec": 38.4,
    "determinism_score": 20.0,
    "failure_rate": 0.1,
    "retry_rate": 0.2
  }
}
```
