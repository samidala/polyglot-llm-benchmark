package api

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/user/polyglot-llm-benchmark/internal/benchmark"
	"github.com/user/polyglot-llm-benchmark/internal/client"
	"github.com/user/polyglot-llm-benchmark/internal/metrics"
)

type Handler struct {
	pythonClient *client.PythonClient
	metricsStore *metrics.Store
	runner       *benchmark.Runner
}

func NewHandler(pc *client.PythonClient, ms *metrics.Store, r *benchmark.Runner) *Handler {
	return &Handler{
		pythonClient: pc,
		metricsStore: ms,
		runner:       r,
	}
}

func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	var req client.GenerateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	resp, err := h.pythonClient.Generate(r.Context(), req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp)
}

func (h *Handler) Benchmark(w http.ResponseWriter, r *http.Request) {
	type BenchmarkReq struct {
		Prompt      string `json:"prompt"`
		Iterations  int    `json:"iterations"`
		Concurrency int    `json:"concurrency"`
		Export      string `json:"export"` // "json" or "csv"
	}

	var req BenchmarkReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.Iterations == 0 {
		req.Iterations = 3
	}
	if req.Concurrency == 0 {
		req.Concurrency = 1
	}

	summary, err := h.runner.RunSweep(r.Context(), req.Prompt, req.Iterations, req.Concurrency)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	stats := h.metricsStore.GetStats()

	// Merge summary into stats
	combined := make(map[string]interface{})
	for temp, s := range stats {
		if sum, ok := summary[temp]; ok {
			// Merge maps
			merged := s.(map[string]interface{})
			for k, v := range sum.(map[string]interface{}) {
				merged[k] = v
			}
			combined[temp] = merged
		} else {
			combined[temp] = s
		}
	}

	if req.Export == "csv" {
		w.Header().Set("Content-Type", "text/csv")
		writer := csv.NewWriter(w)
		writer.Write([]string{"Temperature", "AvgTTFT", "AvgLatency", "AvgTPS", "RetryRate", "FailureRate", "Determinism"})

		for temp, data := range combined {
			d := data.(map[string]interface{})
			writer.Write([]string{
				temp,
				fmt.Sprintf("%.2f", d["avg_ttft_ms"]),
				fmt.Sprintf("%.2f", d["avg_latency_ms"]),
				fmt.Sprintf("%.2f", d["avg_tokens_per_sec"]),
				fmt.Sprintf("%.2f", d["retry_rate"]),
				fmt.Sprintf("%.2f", d["failure_rate"]),
				fmt.Sprintf("%.2f", d["determinism_score"]),
			})
		}
		writer.Flush()
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(combined)
}

func (h *Handler) Metrics(w http.ResponseWriter, r *http.Request) {
	stats := h.metricsStore.GetStats()
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}
