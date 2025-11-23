package utils

import (
	"crypto/rand"
	"encoding/base64"
	"fmt"
)

func CreateRandomKey(length int) (string, error) {
	key := make([]byte, length)

	if _, err := rand.Read(key); err != nil {
		fmt.Println(err)

		return "", err
	}

	encodedKey := base64.StdEncoding.EncodeToString(key)

	return encodedKey, nil
}
