package calcer

// ComputeERNeededFromConfig is the shared entrypoint for CLI and WASM callers.
func ComputeERNeededFromConfig(cfgStr string, iterations int, percentile float64) ([]CharERResult, error) {
	return ComputeERFromOptimizer(cfgStr, iterations, percentile)
}
