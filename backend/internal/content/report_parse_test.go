package content

import (
	"testing"
)

func TestParseGeneratedReport(t *testing.T) {
	r, ok, err := ParseGeneratedReport(`prefix {"score":8.2,"summary":"清晰","strengths":["节奏"],"weaknesses":[],"nextTopicSuggestions":["幕后"],"sentiment":{"positive":0.7,"neutral":0.2,"negative":0.1}} suffix`)
	if err != nil || !ok || r.Score != 8.2 {
		t.Fatalf("unexpected %#v %v %v", r, ok, err)
	}
}
func TestParseGeneratedReportRejectsBadDistribution(t *testing.T) {
	_, ok, err := ParseGeneratedReport(`{"summary":"x","sentiment":{"positive":1,"neutral":1,"negative":0}}`)
	if err == nil || ok {
		t.Fatal("expected invalid distribution")
	}
}
