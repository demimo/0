// Package random — случайные строки: токены сессий и коды.
package random

import (
	"crypto/rand"
	"encoding/hex"
)

// Возвращает случайную hex-строку из n байт.
func Token(n int) (string, error) {
	// заполняем n байт случайными значениями
	b := make([]byte, n)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}

	// переводим байты в hex-строку
	return hex.EncodeToString(b), nil
}
