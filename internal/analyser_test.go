package internal

import "testing"

func TestAnalysisCutoff(t *testing.T) {
	source := `
package main

func foo() {
	for {
	}
}
`

	results := AnalyseWithConfig(
		source,
		"foo",
		AnalysisConfig{MaxTotalSteps: 10},
	)

	if len(results) != 1 {
		t.Fatalf("expected 1 state, got %d", len(results))
	}

	state := results[0]

	if state.Status != StatusCutoff {
		t.Fatalf("expected cutoff, got %s", state.Status)
	}

	if state.Steps != 10 {
		t.Errorf("expected 10 steps, got %d", state.Steps)
	}

	if state.Analyser.Stats.TotalSteps != 10 {
		t.Error("unexpected total step count")
	}
}

func TestAnalysisCompleted(t *testing.T) {
	source := `
package main

func foo() int {
	return 42
}
`

	results := AnalyseWithConfig(
		source,
		"foo",
		AnalysisConfig{MaxTotalSteps: 1},
	)

	if len(results) != 1 {
		t.Fatalf("expected 1 state, got %d", len(results))
	}

	if results[0].Status != StatusReturned {
		t.Fatalf("expected returned, got %s", results[0].Status)
	}
}

func TestAnalysisPendingStates(t *testing.T) {
	source := `
package main

func foo(x int) int {
	if x > 0 {
		return x + 1
	}

	return x - 1
}
`

	results := AnalyseWithConfig(
		source,
		"foo",
		AnalysisConfig{MaxTotalSteps: 3},
	)

	if len(results) != 2 {
		t.Fatalf("expected 2 states, got %d", len(results))
	}

	for _, state := range results {
		if state.Status != StatusCutoff {
			t.Errorf("expected cutoff, got %s", state.Status)
		}
	}
}
