package utils

import (
	"crypto/rand"
	"encoding/base64"
	"strings"
)

func GenerateShortPublicToken() (string, error) {
	b := make([]byte, 16)
	_, err := rand.Read(b)
	if err != nil {
		return "", err
	}
	token := base64.URLEncoding.EncodeToString(b)
	// Remove any non-alphanumeric characters to make it URL-safe
	return strings.TrimRight(token, "="), nil
}
