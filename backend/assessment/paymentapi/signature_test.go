package paymentapi

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"testing"
	"time"
)

func TestVerifySignature(t *testing.T) {

	now := time.Now()
	secret := "test-secret"
	body := []byte(`{"amount":"500.00"}`)

	sign := func(body []byte, timestamp string) string {
		mac := hmac.New(
			sha256.New,
			[]byte(secret),
		)

		mac.Write([]byte(timestamp + "."))
		mac.Write(body)

		return hex.EncodeToString(mac.Sum(nil))
	}

	timestamp := strconv.FormatInt(now.Unix(), 10)
	signature := sign(body, timestamp)

	t.Run("valid signature", func(t *testing.T) {

		if !VerifySignature(
			body, timestamp, signature, secret, now,
		) {
			t.Fatal("valid signature rejected")
		}
	})

	t.Run("modified body", func(t *testing.T) {

		if VerifySignature(
			[]byte(`{"amount":"900.00"}`),
			timestamp, signature, secret, now,
		) {
			t.Fatal("modified body accepted")
		}
	})

	t.Run("wrong secret", func(t *testing.T) {

		if VerifySignature(
			body, timestamp, signature, "wrong", now,
		) {
			t.Fatal("wrong secret accepted")
		}
	})

	t.Run("expired request", func(t *testing.T) {

		expired := strconv.FormatInt(
			now.Add(-10*time.Minute).Unix(),
			10,
		)

		if VerifySignature(
			body, expired, sign(body, expired), secret, now,
		) {
			t.Fatal("expired request accepted")
		}
	})

	t.Run("missing signature", func(t *testing.T) {

		if VerifySignature(
			body, timestamp, "", secret, now,
		) {
			t.Fatal("missing signature accepted")
		}
	})
}
