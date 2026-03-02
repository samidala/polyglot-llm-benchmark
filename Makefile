.PHONY: run-python run-go test-python test-go build

PYTHON_URL=http://localhost:8000
GO_PORT=8080

run-python:
	cd python-llm && ./venv/bin/uvicorn main:app --host 0.0.0.0 --port 8000 --reload

run-go:
	cd go-service && PYTHON_LLM_URL=$(PYTHON_URL) PORT=$(GO_PORT) go run cmd/main.go

test-python:
	cd python-llm && export PYTHONPATH=$$PYTHONPATH:. && python3 -m pytest tests/

test-go:
	cd go-service && go test ./...

build:
	cd python-llm && docker build -t python-llm-service .
	@echo "Go service can be built with 'go build -o go-api ./cmd/main.go' in go-service directory"

setup-ollama:
	@echo "1. Install Ollama from https://ollama.com"
	@echo "2. run: ollama pull llama3:8b"
	@echo "3. run: ollama serve"
