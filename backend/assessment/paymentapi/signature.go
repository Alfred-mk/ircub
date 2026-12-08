package paymentapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"time"
)

func VerifySignature(
	body []byte,
	timestamp string,
	signature string,
	secret string,
	now time.Time,
) bool {

	if secret == "" {
		return false
	}

	unixTime, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return false
	}

	signedAt := time.Unix(unixTime, 0)

	// Reject expired requests and excessive clock skew.
	if signedAt.Before(now.Add(-5*time.Minute)) ||
		signedAt.After(now.Add(5*time.Minute)) {
		return false
	}

	provided, err := hex.DecodeString(signature)
	if err != nil {
		return false
	}

	mac := hmac.New(sha256.New, []byte(secret))

	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(body)

	expected := mac.Sum(nil)

	return hmac.Equal(expected, provided)
}
