package core

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"fmt"
	"io"
	"os"
)

func Encrypt(key []byte, fileInfo FileInfo) error {

	// read file
	plaintext, err := os.ReadFile(fileInfo.InputPath)
	if err != nil {
		return fmt.Errorf("error while read file: %w", err)
	}

	// create blok cipher AES
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("error while creating cipher AES: %w", err)
	}

	// create GCM (Galois/Counter Mode)
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("error while creating GCM: %w", err)
	}

	// create random nonce/IV (Initialization Vector)
	// nonce is random value must be unique for every encrypt operation.
	nonce := make([]byte, aesGCM.NonceSize())
	if _, err = io.ReadFull(rand.Reader, nonce); err != nil {
		return fmt.Errorf("error while creating nonce: %w", err)
	}

	// Enkripsi data
	// encrypt data
	// output = Nonce + Ciphertext (Ciphertext already included tag otentikasi GCM)
	ciphertext := aesGCM.Seal(nonce, nonce, plaintext, nil)

	// write encrypted data to output file
	if err := os.WriteFile(fileInfo.GetOutput(), ciphertext, 0644); err != nil {
		return fmt.Errorf("failed write encrypted file: %w", err)
	}

	return nil
}
