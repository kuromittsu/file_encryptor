package core

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
)

func DeleteFile(filePath string) error {

	return os.Remove(filePath)
}

func CheckKey(key string) error {

	if contains([]int{16, 24, 32}, len(key)) {
		return nil
	}
	return errors.New("key ( -key ) length must be 16 / 24 / 32")
}

// local functions

func contains(slice []int, value int) bool {
	for _, element := range slice {
		if element == value {
			return true // Value found
		}
	}
	return false // Value not found
}

func getNormalizeDir(inputPath, dir string) string {

	normalizedDir := filepath.ToSlash(dir)
	if strings.HasPrefix(inputPath, "./") && !strings.HasPrefix(normalizedDir, "./") {
		normalizedDir = "./" + normalizedDir
	}
	if !strings.HasSuffix(normalizedDir, "/") {
		normalizedDir += "/"
	}
	return normalizedDir
}

func filterExt(ext string) string {
	if strings.HasPrefix(".", ext) {
		return ext[1:]
	}
	return "." + ext
}
