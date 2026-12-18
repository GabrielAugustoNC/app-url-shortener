package shortener

import (
	"crypto/rand"
	"encoding/base64"
)

const codeLen = 6

// Generate returns a URL-safe random code of codeLen characters.
func Generate() (string, error) {
	buf := make([]byte, codeLen)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	// base64 URL-safe, trim padding, take first codeLen chars
	encoded := base64.RawURLEncoding.EncodeToString(buf)
	return encoded[:codeLen], nil
}
