package utils

import (
	"crypto/sha256"
	"encoding/hex"
)

// Returns the SHA256 hash of the string (v = value)
func GetHash(v string) string {
	hash := sha256.Sum256([]byte(v))
	return hex.EncodeToString(hash[:])
}

// Compares the hashes of two string (r = remote, l = local)
func CompareHashes(r, l string) bool {
	remoteHash := GetHash(r)
	localHash := GetHash(l)

	return remoteHash == localHash
}
