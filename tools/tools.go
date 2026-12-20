package tools

import (
	"errors"
	"io"
	"os"
)

func isText(b []byte) bool {
	if len(b) == 0 {
		return true
	}
	for _, v := range b {
		if v == 0x00 {
			return false
		}
	}
	return true
}

func ReadFile(path string) (string, error) {
	file, err := os.OpenFile(path, os.O_RDONLY, 0)
	if err != nil {
		return "", err
	}
	defer file.Close()
	b := make([]byte, 8000)
	n, err := file.ReadAt(b, 0)
	if err != nil && err != io.EOF {
		return "", err
	}
	if !isText(b[:n]) {
		return "", errors.New("is not text file")
	}
	b, err = io.ReadAll(file)
	if err != nil {
		return "", err
	}
	return string(b), nil
}
