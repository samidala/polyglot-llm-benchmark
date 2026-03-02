package benchmark

import (
	"context"
	"fmt"
	"sync"

	"github.com/user/polyglot-llm-benchmark/internal/client"
	"github.com/user/polyglot-llm-benchmark/internal/metrics"
)

type Result struct {
	Temperature float64
	Success     bool
	TTFT        float64
	Latency     float64
	TPS         float64
	RetryCount  int
	Output      string
}

type Runner struct {
	pythonClient *client.PythonClient
	metricsStore *metrics.Store
}

func NewRunner(pc *client.PythonClient, ms *metrics.Store) *Runner {
	return &Runner{
		pythonClient: pc,
		metricsStore: ms,
	}
}

func (r *Runner) RunSweep(ctx context.Context, prompt string, iterations int, concurrency int) (map[string]interface{}, error) {
	temps := []float64{0.0, 0.3, 0.7, 1.0}
	results := make(map[float64][]Result)
	var mu sync.Mutex

	for _, temp := range temps {
		sem := make(chan struct{}, concurrency)
		var wg sync.WaitGroup

		for i := 0; i < iterations; i++ {
			wg.Add(1)
			go func(t float64) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				resp, err := r.pythonClient.Generate(ctx, client.GenerateRequest{
					Prompt:      prompt,
					Temperature: t,
					MaxTokens:   500,
				})

				res := Result{Temperature: t}
				if err == nil {
					res.Success = resp.ValidationPassed
					res.TTFT = resp.Metrics.TTFTMs
					res.Latency = resp.Metrics.TotalLatencyMs
					res.TPS = resp.Metrics.TokensPerSecond
					res.RetryCount = resp.Metrics.RetryCount
					res.Output = resp.RawOutput

					r.metricsStore.Record(
						fmt.Sprintf("%.1f", t),
						res.TTFT, res.Latency, res.TPS,
						resp.Metrics.InputTokens, resp.Metrics.OutputTokens,
						res.RetryCount, res.Success,
					)
				}

				mu.Lock()
				results[t] = append(results[t], res)
				mu.Unlock()
			}(temp)
		}
		wg.Wait()
	}

	return r.calculateBenchmarkStats(results), nil
}

func (r *Runner) calculateBenchmarkStats(results map[float64][]Result) map[string]interface{} {
	summary := make(map[string]interface{})
	for temp, resList := range results {
		var exactMatches int
		if len(resList) > 1 {
			first := resList[0].Output
			for i := 1; i < len(resList); i++ {
				if resList[i].Output == first {
					exactMatches++
				}
			}
		}

		determinism := 0.0
		if len(resList) > 1 {
			determinism = float64(exactMatches) / float64(len(resList)-1) * 100
		} else {
			determinism = 100.0
		}

		tempStr := fmt.Sprintf("%.1f", temp)
		summary[tempStr] = map[string]interface{}{
			"determinism_score": determinism,
		}
	}
	return summary
}
