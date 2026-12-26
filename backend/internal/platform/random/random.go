package random

import (
	"crypto/rand"
	"encoding/hex"
)

func Token(n int) (string, error) {

	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	return hex.EncodeToString(b), nil
}
