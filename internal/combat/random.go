package combat

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
)

func NewRollSeed() ([32]byte, error) {
	var seed [32]byte
	_, err := rand.Read(seed[:])
	return seed, err
}

// Roll is a stable draw in [0,1). Persisted seed, event sequence and effect domain
// identify a draw across retries, transaction rollbacks and server restarts.
// Use 53 random bits so the float conversion cannot round up to 1.
func Roll(seed [32]byte, sequence int, domain string) float64 {
	mac := hmac.New(sha256.New, seed[:])
	var number [8]byte
	binary.BigEndian.PutUint64(number[:], uint64(sequence))
	_, _ = mac.Write(number[:])
	_, _ = mac.Write([]byte(domain))
	digest := mac.Sum(nil)
	return float64(binary.BigEndian.Uint64(digest[:8])>>11) / (1 << 53)
}
