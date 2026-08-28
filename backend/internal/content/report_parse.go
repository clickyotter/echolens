package content

import (
	"encoding/json"
	"fmt"
	"strings"
)

type GeneratedReport struct {
	Score       float64            `json:"score"`
	Summary     string             `json:"summary"`
	Strengths   []string           `json:"strengths"`
	Weaknesses  []string           `json:"weaknesses"`
	Suggestions []string           `json:"nextTopicSuggestions"`
	Sentiment   map[string]float64 `json:"sentiment"`
}

func ParseGeneratedReport(raw string) (GeneratedReport, bool, error) {
	start := strings.Index(raw, "{")
	end := strings.LastIndex(raw, "}")
	if start < 0 || end <= start {
		return GeneratedReport{}, false, fmt.Errorf("structured report JSON not found")
	}
	var report GeneratedReport
	if err := json.Unmarshal([]byte(raw[start:end+1]), &report); err != nil {
		return GeneratedReport{}, false, err
	}
	if strings.TrimSpace(report.Summary) == "" {
		return report, false, fmt.Errorf("report summary is required")
	}
	sum := 0.0
	for _, key := range []string{"positive", "neutral", "negative"} {
		value := report.Sentiment[key]
		if value < 0 || value > 1 {
			return report, false, fmt.Errorf("sentiment %s must be between 0 and 1", key)
		}
		sum += value
	}
	if len(report.Sentiment) > 0 && (sum < .98 || sum > 1.02) {
		return report, false, fmt.Errorf("sentiment distribution must sum to 1")
	}
	return report, true, nil
}
