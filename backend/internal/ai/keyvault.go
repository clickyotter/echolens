package ai

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
)

type KeyVault struct{ aead cipher.AEAD }

func NewKeyVault(secret []byte) (*KeyVault, error) {
	block, err := aes.NewCipher(secret)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return nil, err
	}
	return &KeyVault{aead: aead}, nil
}
func (v *KeyVault) Encrypt(value string) ([]byte, error) {
	nonce := make([]byte, v.aead.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, err
	}
	return v.aead.Seal(nonce, nonce, []byte(value), nil), nil
}
func (v *KeyVault) Decrypt(value []byte) (string, error) {
	n := v.aead.NonceSize()
	if len(value) < n {
		return "", fmt.Errorf("encrypted key is too short")
	}
	plain, err := v.aead.Open(nil, value[:n], value[n:], nil)
	return string(plain), err
}
