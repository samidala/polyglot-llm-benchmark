import os
import json
import httpx
import logging
from fastapi import FastAPI, HTTPException, Request
from fastapi.responses import JSONResponse
from pydantic import BaseModel
from typing import Optional, List, Dict, Any

from app.models.schema import LLMStructuredOutput
from app.metrics.collector import MetricsCollector
from app.retry.logic import parse_and_validate, get_correction_prompt

# Configure logging
logging.basicConfig(level=logging.INFO)
logger = logging.getLogger(__name__)

app = FastAPI(title="Python LLM Service")

OLLAMA_BASE_URL = os.getenv("OLLAMA_BASE_URL", "http://localhost:11434")
OLLAMA_MODEL = os.getenv("OLLAMA_MODEL", "llama3:8b")

class GenerateRequest(BaseModel):
    prompt: str
    temperature: float = 0.7
    max_tokens: int = 500

@app.get("/health")
async def health():
    return {"status": "ok"}

async def call_ollama_streaming(prompt: str, temperature: float, max_tokens: int, metrics: MetricsCollector):
    url = f"{OLLAMA_BASE_URL}/api/generate"
    payload = {
        "model": OLLAMA_MODEL,
        "prompt": prompt,
        "options": {
            "temperature": temperature,
            "num_predict": max_tokens,
        },
        "stream": True
    }

    full_response = ""
    metrics.start()
    
    async with httpx.AsyncClient(timeout=60.0) as client:
        async with client.stream("POST", url, json=payload) as response:
            if response.status_code != 200:
                raise HTTPException(status_code=response.status_code, detail="Ollama error")
            
            async for line in response.aiter_lines():
                if not line:
                    continue
                
                metrics.record_first_token()
                chunk = json.loads(line)
                
                if "response" in chunk:
                    full_response += chunk["response"]
                    metrics.record_token()
                
                if chunk.get("done"):
                    # Ollama provides input_tokens (prompt_eval_count) in the last chunk
                    metrics.input_tokens = chunk.get("prompt_eval_count", 0)
                    break
    
    metrics.finish()
    return full_response

@app.post("/generate")
async def generate(request: GenerateRequest):
    metrics = MetricsCollector()
    
    # First attempt
    try:
        raw_output = await call_ollama_streaming(
            request.prompt, 
            request.temperature, 
            request.max_tokens, 
            metrics
        )
        validated_output = parse_and_validate(raw_output, LLMStructuredOutput)
        validation_passed = True
    except Exception as e:
        logger.warning(f"First attempt failed: {str(e)}")
        # Retry logic
        metrics.retry_count = 1
        correction_prompt = f"{request.prompt}\n\n{get_correction_prompt(LLMStructuredOutput)}"
        
        try:
            raw_output = await call_ollama_streaming(
                correction_prompt, 
                request.temperature, 
                request.max_tokens, 
                metrics
            )
            validated_output = parse_and_validate(raw_output, LLMStructuredOutput)
            validation_passed = True
        except Exception as retry_e:
            logger.error(f"Retry attempt failed: {str(retry_e)}")
            return JSONResponse(
                status_code=422,
                content={
                    "validated_output": None,
                    "raw_output": raw_output if 'raw_output' in locals() else str(retry_e),
                    "validation_passed": False,
                    "metrics": metrics.get_metrics(),
                    "error": str(retry_e)
                }
            )

    return {
        "validated_output": validated_output.model_dump() if validated_output else None,
        "raw_output": raw_output,
        "validation_passed": validation_passed,
        "metrics": metrics.get_metrics()
    }

if __name__ == "__main__":
    import uvicorn
    uvicorn.run(app, host="0.0.0.0", port=8000)
