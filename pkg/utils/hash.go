package utils

import (
	"crypto/md5"
	"encoding/hex"
)

// Hash hash
func Hash(str ...string) string {
	hash := md5.New()

	for _, v := range str {
		hash.Write([]byte(v))
	}

	return hex.EncodeToString(hash.Sum(nil))
}
