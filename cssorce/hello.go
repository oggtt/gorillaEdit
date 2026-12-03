package cssorce

import (
	"os"
	"path/filepath"
)

func LoadHello() (string, error) {
	path := filepath.Join("cssorce", "hello.txt")

	data, err := os.ReadFile(path)
	if err != nil {
		return "", err
	}

	return string(data), nil
}
