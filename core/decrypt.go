package core

import (
	"crypto/aes"
	"crypto/cipher"
	"fmt"
	"os"
)

func Decyrpt(key []byte, fileInfo FileInfo) error {

	// read encrypted data (including nonce) from input file
	ciphertextWithNonce, err := os.ReadFile(fileInfo.InputPath)
	if err != nil {
		return fmt.Errorf("error while read encrypted file: %w", err)
	}

	// create block cipher AES
	block, err := aes.NewCipher(key)
	if err != nil {
		return fmt.Errorf("error while creating cipher AES: %w", err)
	}

	// create GCM
	aesGCM, err := cipher.NewGCM(block)
	if err != nil {
		return fmt.Errorf("error while creating GCM: %w", err)
	}

	// separate nonce and ciphertext
	nonceSize := aesGCM.NonceSize()
	if len(ciphertextWithNonce) < nonceSize {
		return fmt.Errorf("file too short to decrypt")
	}

	nonce := ciphertextWithNonce[:nonceSize]
	ciphertext := ciphertextWithNonce[nonceSize:]

	// decrypting data
	plaintext, err := aesGCM.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		// it will fail if wrong key or encrypted file corrupt (failed authentication)
		return fmt.Errorf("decrypt error (wrong key or corrupt data): %w", err)
	}

	// write decrypted data to output file
	if err := os.WriteFile(fileInfo.GetOutput(), plaintext, 0644); err != nil {
		return fmt.Errorf("failed write decrypted file: %w", err)
	}

	return nil
}
