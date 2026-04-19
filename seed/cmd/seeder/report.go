package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// StepResult holds the outcome of a single seed step.
type StepResult struct {
	Step     int           `json:"step"`
	Name     string        `json:"name"`
	Total    int           `json:"total"`
	Success  int           `json:"success"`
	Failed   int           `json:"failed"`
	Skipped  int           `json:"skipped"`
	Duration time.Duration `json:"-"`
	DurationMS int64       `json:"duration_ms"`
	Status   string        `json:"status"`
	Errors   []string      `json:"errors,omitempty"`

	Mu          sync.Mutex     `json:"-"`
	ErrorCounts map[string]int `json:"-"`
}

func (r *StepResult) Rate() float64 {
	if r.Total == 0 {
		return 100
	}
	return float64(r.Success) / float64(r.Total) * 100
}

// SeedReport collects all step results and metadata.
type SeedReport struct {
	Timestamp  time.Time    `json:"timestamp"`
	BaseURL    string       `json:"base_url"`
	Duration   time.Duration `json:"-"`
	DurationMS int64        `json:"duration_ms"`
	Steps      []StepResult `json:"steps"`
	Summary    ReportSummary `json:"summary"`
}

type ReportSummary struct {
	TotalSteps   int    `json:"total_steps"`
	Passed       int    `json:"passed"`
	Partial      int    `json:"partial"`
	Failed       int    `json:"failed"`
	Skipped      int    `json:"skipped"`
	OverallStatus string `json:"overall_status"`
}

// NewStepResult creates a step result. Call Finish() when done.
func NewStepResult(step int, name string) *StepResult {
	return &StepResult{Step: step, Name: name}
}

// Finish computes status from success/total counts.
func (r *StepResult) Finish(duration time.Duration) {
	r.Duration = duration
	r.DurationMS = duration.Milliseconds()
	r.Failed = r.Total - r.Success - r.Skipped

	switch {
	case r.Total == 0:
		r.Status = "skip"
	case r.Success == r.Total:
		r.Status = "pass"
	case r.Success == 0:
		r.Status = "fail"
	default:
		r.Status = "partial"
	}

	// Print error summary if any
	if len(r.ErrorCounts) > 0 {
		for code, count := range r.ErrorCounts {
			fmt.Printf("  ⚠ %s: %d failures\n", code, count)
		}
	}
	for _, e := range r.Errors {
		fmt.Printf("    %s\n", e)
	}
}

// PrintReport prints a summary table to terminal and writes JSON report.
func PrintReport(report *SeedReport, outputDir string) {
	// Compute summary
	for _, s := range report.Steps {
		report.Summary.TotalSteps++
		switch s.Status {
		case "pass":
			report.Summary.Passed++
		case "partial":
			report.Summary.Partial++
		case "fail":
			report.Summary.Failed++
		case "skip":
			report.Summary.Skipped++
		}
	}

	if report.Summary.Failed > 0 {
		report.Summary.OverallStatus = "FAIL"
	} else if report.Summary.Partial > 0 {
		report.Summary.OverallStatus = "PARTIAL"
	} else {
		report.Summary.OverallStatus = "PASS"
	}

	// Print table
	fmt.Println()
	fmt.Println("┌─────┬──────────────────┬──────────┬──────────┬──────────┬────────┬──────────┐")
	fmt.Println("│ #   │ Step             │ Total    │ Success  │ Failed   │ Rate   │ Time     │")
	fmt.Println("├─────┼──────────────────┼──────────┼──────────┼──────────┼────────┼──────────┤")

	for _, s := range report.Steps {
		status := "✓"
		if s.Status == "fail" {
			status = "✗"
		} else if s.Status == "partial" {
			status = "⚠"
		} else if s.Status == "skip" {
			status = "–"
		}

		fmt.Printf("│ %s %d │ %-16s │ %8d │ %8d │ %8d │ %5.1f%% │ %8s │\n",
			status, s.Step,
			truncate(s.Name, 16),
			s.Total, s.Success, s.Failed,
			s.Rate(),
			formatDuration(s.Duration),
		)
	}

	fmt.Println("├─────┴──────────────────┴──────────┴──────────┴──────────┴────────┴──────────┤")
	fmt.Printf("│ Overall: %-7s  │  Steps: %d pass, %d partial, %d fail  │  Total: %-8s │\n",
		report.Summary.OverallStatus,
		report.Summary.Passed,
		report.Summary.Partial,
		report.Summary.Failed,
		formatDuration(report.Duration),
	)
	fmt.Println("└─────────────────────────────────────────────────────────────────────────────┘")

	// Write JSON report
	os.MkdirAll(outputDir, 0755)
	filename := fmt.Sprintf("seed-report-%s.json", report.Timestamp.Format("2006-01-02T15-04-05"))
	reportPath := filepath.Join(outputDir, filename)

	report.DurationMS = report.Duration.Milliseconds()
	b, _ := json.MarshalIndent(report, "", "  ")
	os.WriteFile(reportPath, b, 0644)

	// Also write latest
	latestPath := filepath.Join(outputDir, "seed-report-latest.json")
	os.WriteFile(latestPath, b, 0644)

	fmt.Printf("\n  Report: %s\n", reportPath)
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s + strings.Repeat(" ", n-len(s))
	}
	return s[:n-1] + "…"
}

func formatDuration(d time.Duration) string {
	if d < time.Second {
		return fmt.Sprintf("%dms", d.Milliseconds())
	}
	if d < time.Minute {
		return fmt.Sprintf("%.1fs", d.Seconds())
	}
	return fmt.Sprintf("%.1fm", d.Minutes())
}
