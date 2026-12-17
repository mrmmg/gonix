package webauth

import (
	"crypto/rand"
	"strings"
)

const (
	recoveryCount = 10
	// 10 characters from a 32 letter alphabet: 50 bits each.
	recoveryAlphabet = "abcdefghijkmnpqrstuvwxyz23456789"
	recoveryLen      = 10
)

// NewRecoveryCodes returns plaintext codes (shown once) and the hashes to
// store.
func NewRecoveryCodes() (plain, hashes []string, err error) {
	for i := 0; i < recoveryCount; i++ {
		b := make([]byte, recoveryLen)
		if _, err := rand.Read(b); err != nil {
			return nil, nil, err
		}
		for j := range b {
			b[j] = recoveryAlphabet[int(b[j])%len(recoveryAlphabet)]
		}
		code := string(b[:5]) + "-" + string(b[5:])
		h, err := HashPassword(normalizeRecovery(code))
		if err != nil {
			return nil, nil, err
		}
		plain, hashes = append(plain, code), append(hashes, h)
	}
	return plain, hashes, nil
}

func normalizeRecovery(c string) string {
	return strings.ToLower(strings.NewReplacer("-", "", " ", "").Replace(strings.TrimSpace(c)))
}

// looksLikeRecoveryCode tells a recovery code from a 6 digit TOTP code.
func looksLikeRecoveryCode(c string) bool {
	return len(normalizeRecovery(c)) == recoveryLen
}

// UseRecoveryCode finds code among hashes. It returns the hash list with the
// used code removed.
func UseRecoveryCode(hashes []string, code string) ([]string, bool) {
	n := normalizeRecovery(code)
	if len(n) != recoveryLen {
		return hashes, false
	}
	found := -1
	for i, h := range hashes {
		// Check every hash so the time does not reveal the position.
		if CheckPassword(n, h) && found < 0 {
			found = i
		}
	}
	if found < 0 {
		return hashes, false
	}
	out := make([]string, 0, len(hashes)-1)
	out = append(out, hashes[:found]...)
	return append(out, hashes[found+1:]...), true
}
