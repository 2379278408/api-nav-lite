package security

import (
	"crypto/md5"
	"encoding/hex"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

func HashPassword(password string) (string, error) {
	hashed, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return "", err
	}
	return string(hashed), nil
}

func VerifyPassword(storedHash, password string) (match bool, needsUpgrade bool) {
	if storedHash == "" {
		return false, false
	}

	if IsLegacyMD5Hash(storedHash) {
		return strings.EqualFold(storedHash, LegacyMD5String(password)), true
	}

	return bcrypt.CompareHashAndPassword([]byte(storedHash), []byte(password)) == nil, false
}

func LegacyMD5String(password string) string {
	sum := md5.Sum([]byte(password))
	return hex.EncodeToString(sum[:])
}

func IsLegacyMD5Hash(value string) bool {
	if len(value) != 32 {
		return false
	}
	_, err := hex.DecodeString(strings.ToLower(value))
	return err == nil
}
