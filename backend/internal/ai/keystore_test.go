package ai

import (
	"testing"
)

func TestKeyStoreMasksAndFingerprints(t *testing.T) {
	v, err := NewKeyVault([]byte("01234567890123456789012345678901"))
	if err != nil {
		t.Fatal(err)
	}
	s := NewKeyStore(v)
	r, err := s.Put("k1", "deepseek", "Primary", "https://api.deepseek.com/v1", "deepseek-chat", "sk-123456789")
	if err != nil {
		t.Fatal(err)
	}
	if r.MaskedKey == "sk-123456789" || r.Fingerprint == "" {
		t.Fatalf("key leaked or fingerprint missing: %#v", r)
	}
}
