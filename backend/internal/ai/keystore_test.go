package ai

import (
	"strings"
	"testing"
)

func TestKeyStoreMasksAndFingerprints(t *testing.T) {
	v, err := NewKeyVault([]byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	s := NewKeyStore(v)
	sample := strings.Repeat("test", 4)
	r, err := s.Put("k1", "deepseek", "Primary", "https://api.deepseek.com/v1", "deepseek-chat", sample)
	if err != nil {
		t.Fatal(err)
	}
	if r.MaskedKey == sample || r.Fingerprint == "" {
		t.Fatalf("key leaked or fingerprint missing: %#v", r)
	}
}
