import time
from typing import Dict, Any

class MetricsCollector:
    def __init__(self):
        self.start_time: float = 0.0
        self.ttft_time: float = 0.0
        self.end_time: float = 0.0
        self.output_tokens: int = 0
        self.input_tokens: int = 0
        self.retry_count: int = 0

    def start(self):
        self.start_time = time.perf_counter()

    def record_first_token(self):
        if self.ttft_time == 0.0:
            self.ttft_time = time.perf_counter()

    def record_token(self):
        self.output_tokens += 1

    def finish(self):
        self.end_time = time.perf_counter()

    def get_metrics(self) -> Dict[str, Any]:
        total_latency_ms = (self.end_time - self.start_time) * 1000 if self.end_time > 0 and self.start_time > 0 else 0.0
        ttft_ms = (self.ttft_time - self.start_time) * 1000 if self.ttft_time > 0 and self.start_time > 0 else 0.0
        
        # total_latency_seconds = total_latency_ms / 1000
        # tokens_per_second = self.output_tokens / total_latency_seconds if total_latency_seconds > 0 else 0
        
        # Total latency for T/s should be from first token to last token or start to last? 
        # Request says tokens_per_second = output_tokens / total_latency_seconds
        tokens_per_second = self.output_tokens / (total_latency_ms / 1000) if total_latency_ms > 0 else 0

        return {
            "ttft_ms": round(ttft_ms, 2),
            "total_latency_ms": round(total_latency_ms, 2),
            "tokens_per_second": round(tokens_per_second, 2),
            "input_tokens": self.input_tokens,
            "output_tokens": self.output_tokens,
            "retry_count": self.retry_count
        }
