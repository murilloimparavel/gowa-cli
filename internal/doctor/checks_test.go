package doctor

import "testing"

func TestRunAll_Returns10Checks(t *testing.T) {
	results := RunAll(false)
	if len(results) != 10 {
		t.Errorf("expected 10 checks, got %d", len(results))
	}

	// Verify all results have valid status
	for _, r := range results {
		switch r.Status {
		case StatusPass, StatusWarn, StatusFail:
			// ok
		default:
			t.Errorf("check %s has invalid status: %s", r.Name, r.Status)
		}
		if r.Name == "" {
			t.Error("check has empty name")
		}
		if r.Message == "" {
			t.Error("check has empty message")
		}
	}
}

func TestHasFailures(t *testing.T) {
	allPass := []CheckResult{
		{Status: StatusPass},
		{Status: StatusWarn},
	}
	if HasFailures(allPass) {
		t.Error("expected no failures with PASS and WARN")
	}

	withFail := []CheckResult{
		{Status: StatusPass},
		{Status: StatusFail},
	}
	if !HasFailures(withFail) {
		t.Error("expected failure detected")
	}
}
