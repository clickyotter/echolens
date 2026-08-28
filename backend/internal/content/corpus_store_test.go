package content

import "testing"

func TestCorpusStoreDeduplicates(t *testing.T) {
	s := NewCorpusStore()
	a := NewCorpusArtifact("BV1", "comment", "test", "same")
	if !s.Put(a) || s.Put(a) {
		t.Fatal("expected duplicate to be rejected")
	}
	if s.Count("BV1", "comment") != 1 {
		t.Fatal("unexpected count")
	}
}
