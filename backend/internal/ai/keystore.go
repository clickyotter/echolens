package ai

import (
	"crypto/sha256"
	"encoding/hex"
	"sync"
	"time"
)

type KeyRecord struct {
	ID          string    `json:"id"`
	Provider    string    `json:"provider"`
	DisplayName string    `json:"displayName"`
	BaseURL     string    `json:"baseUrl"`
	Model       string    `json:"model"`
	Fingerprint string    `json:"fingerprint"`
	MaskedKey   string    `json:"maskedKey"`
	CreatedAt   time.Time `json:"createdAt"`
}
type KeyStore struct {
	mu      sync.RWMutex
	vault   *KeyVault
	records map[string]struct {
		record    KeyRecord
		encrypted []byte
	}
}

func NewKeyStore(vault *KeyVault) *KeyStore {
	return &KeyStore{vault: vault, records: map[string]struct {
		record    KeyRecord
		encrypted []byte
	}{}}
}
func (s *KeyStore) Put(id, provider, name, baseURL, model, key string) (KeyRecord, error) {
	encrypted, err := s.vault.Encrypt(key)
	if err != nil {
		return KeyRecord{}, err
	}
	sum := sha256.Sum256([]byte(key))
	fp := hex.EncodeToString(sum[:])[:12]
	masked := "••••••"
	if len(key) > 8 {
		masked = key[:4] + "••••" + key[len(key)-4:]
	}
	record := KeyRecord{ID: id, Provider: provider, DisplayName: name, BaseURL: baseURL, Model: model, Fingerprint: fp, MaskedKey: masked, CreatedAt: time.Now()}
	s.mu.Lock()
	s.records[id] = struct {
		record    KeyRecord
		encrypted []byte
	}{record, encrypted}
	s.mu.Unlock()
	return record, nil
}
func (s *KeyStore) List() []KeyRecord {
	s.mu.RLock()
	defer s.mu.RUnlock()
	out := make([]KeyRecord, 0, len(s.records))
	for _, v := range s.records {
		out = append(out, v.record)
	}
	return out
}
func (s *KeyStore) Delete(id string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	if _, ok := s.records[id]; !ok {
		return false
	}
	delete(s.records, id)
	return true
}
