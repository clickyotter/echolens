package content

import (
	"strings"
	"testing"
)

func TestCorpusArtifactHashesContent(t *testing.T) {
	a := NewCorpusArtifact("BV1", "comment", "bilibili", "hello")
	if a.ContentHash == "" || strings.Contains(a.ContentHash, "hello") {
		t.Fatal("content hash should not contain raw content")
	}
}
