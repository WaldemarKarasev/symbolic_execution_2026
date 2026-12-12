package internal

import "time"

type AnalysisConfig struct {
	MaxTotalSteps int
}

func DefaultAnalysisConfig() AnalysisConfig {
	return AnalysisConfig{
		MaxTotalSteps: 10000,
	}
}

type AnalysisStats struct {
	TotalSteps   int
	SolverChecks int
	Elapsed      time.Duration
}
