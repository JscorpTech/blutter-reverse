package crypto

import (
	"crypto/sha256"
	"encoding/hex"
)

// ReverseString belgima-belgi teskari aylantiradi (SHA256 hex uchun)
func ReverseString(s string) string {
	r := []rune(s)
	for i, j := 0, len(r)-1; i < j; i, j = i+1, j-1 {
		r[i], r[j] = r[j], r[i]
	}
	return string(r)
}

// CalcSecretKey OpenBudget secretKey formulasi:
//
//	sha256( reverse( sha256( obHash + boardID + "-" + toFormatPhone(phone) ) ) )
func CalcSecretKey(obHash, boardID, formattedPhone string) string {
	input := obHash + boardID + "-" + formattedPhone
	h1 := sha256.Sum256([]byte(input))
	h1hex := hex.EncodeToString(h1[:])
	h2 := sha256.Sum256([]byte(ReverseString(h1hex)))
	return hex.EncodeToString(h2[:])
}
