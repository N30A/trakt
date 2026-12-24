package apikey

// https://apikeys.guide/

import (
	"crypto/rand"
	"encoding/hex"
	"strings"
	"time"
)

const (
	entropy  = 32 // 256 bits
	alphabet = "abcdefghijklmnopqrstuvwxyz0123456789_"
)

type Key struct {
	ID         int
	Name       string
	SecretHash string
	ExpiresAt  *time.Time
	RevokedAt  *time.Time
	LastUsedAt *time.Time
	CreatedAt  time.Time
}

func GenerateSecret() string {
	b := make([]byte, entropy)
	rand.Read(b)
	return hex.EncodeToString(b)
}

func IsValidName(name string) bool {
	if name == "" {
		return false
	}

	for _, r := range name {
		if !strings.ContainsRune(alphabet, r) {
			return false
		}
	}
	return true
}

func Build(name, secret string) string {
	return name + "_" + secret
}

func Split(key string) (name, secret string, ok bool) {
	name, secret, ok = strings.CutLast(key, "_")
	if !ok {
		return "", "", false
	}
	return name, secret, true
}
