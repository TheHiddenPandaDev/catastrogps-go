package catastrogps

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"
)

const (
	SignatureHeader           = "X-CatastroGPS-Signature"
	TimestampHeader           = "X-CatastroGPS-Timestamp"
	DefaultSignatureTolerance = 5 * time.Minute
	signatureScheme           = "sha256="
)

var (
	ErrWebhookSignature = errors.New("catastrogps: webhook signature does not match")
	ErrWebhookMalformed = errors.New("catastrogps: webhook signature or timestamp is missing or malformed")
	ErrWebhookExpired   = errors.New("catastrogps: webhook timestamp is outside the tolerance window")
	ErrWebhookBody      = errors.New("catastrogps: webhook body is not JSON")
)

func SignWebhookPayload(secret, timestamp string, payload []byte) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(timestamp))
	mac.Write([]byte("."))
	mac.Write(payload)
	return signatureScheme + hex.EncodeToString(mac.Sum(nil))
}

func VerifyWebhookSignature(payload []byte, signature, timestamp, secret string, now time.Time,
	tolerance time.Duration) (*Event, error) {
	signature = strings.TrimSpace(signature)
	timestamp = strings.TrimSpace(timestamp)
	if secret == "" || !strings.HasPrefix(signature, signatureScheme) {
		return nil, ErrWebhookMalformed
	}
	sentAt, err := strconv.ParseInt(timestamp, 10, 64)
	if err != nil {
		return nil, ErrWebhookMalformed
	}
	if tolerance <= 0 {
		tolerance = DefaultSignatureTolerance
	}
	age := now.Sub(time.Unix(sentAt, 0))
	if age > tolerance || age < -tolerance {
		return nil, ErrWebhookExpired
	}
	if !hmac.Equal([]byte(SignWebhookPayload(secret, timestamp, payload)), []byte(signature)) {
		return nil, ErrWebhookSignature
	}
	var event Event
	if err := json.Unmarshal(payload, &event); err != nil {
		return nil, ErrWebhookBody
	}
	return &event, nil
}
