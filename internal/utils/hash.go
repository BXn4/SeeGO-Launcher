package utils

import (
	"crypto/sha256"
	"encoding/hex"
	"io"
	"os"

	"github.com/charmbracelet/log"
)

// Returns the SHA256 hash of the string (v = value)
func GetHash(v string) string {
	hash := sha256.Sum256([]byte(v))
	return hex.EncodeToString(hash[:])
}

func GetFileHash(data []byte) string {
	sum := sha256.Sum256(data)
	return hex.EncodeToString(sum[:])
}

// Compares the hashes of two string (r = remote, l = local)
func CompareStringHashes(r, l string) bool {
	remoteHash := GetHash(r)
	localHash := GetHash(l)

	return remoteHash == localHash
}

func CompareHashes(r, l string) bool {
	return r == l
}

func CompareFileHash(path, expect string) bool {
	file, err := os.Open(path)
	if err != nil {
		log.Warnf("File / path is missing: %v", path)
		return false
	}

	defer file.Close()

	hash := sha256.New()
	_, err = io.Copy(hash, file)
	if err != nil {
		return false
	}

	/* println(hex.EncodeToString(hash.Sum(nil)))
	println(expect) */

	return hex.EncodeToString(hash.Sum(nil)) == expect
}
