package jwtutil

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var (
	errInvalidToken   = errors.New("jwtutil: invalid token")
	errInvalidSegment = errors.New("jwtutil: invalid token segment")
)

func SignHS256(claims map[string]interface{}, key []byte) (string, error) {
	header := map[string]string{"alg": "HS256", "typ": "JWT"}
	headerJSON, err := json.Marshal(header)
	if err != nil {
		return "", fmt.Errorf("jwtutil: encode header: %w", err)
	}
	payloadJSON, err := json.Marshal(claims)
	if err != nil {
		return "", fmt.Errorf("jwtutil: encode claims: %w", err)
	}
	headerSegment := base64.RawURLEncoding.EncodeToString(headerJSON)
	payloadSegment := base64.RawURLEncoding.EncodeToString(payloadJSON)
	signingString := strings.Join([]string{headerSegment, payloadSegment}, ".")
	mac := hmac.New(sha256.New, key)
	if _, err := mac.Write([]byte(signingString)); err != nil {
		return "", fmt.Errorf("jwtutil: sign: %w", err)
	}
	signature := mac.Sum(nil)
	signatureSegment := base64.RawURLEncoding.EncodeToString(signature)
	return strings.Join([]string{signingString, signatureSegment}, "."), nil
}

func ParseHS256(token string, dest interface{}, key []byte) error {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return errInvalidToken
	}
	signingString := strings.Join(parts[:2], ".")
	signature, err := base64.RawURLEncoding.DecodeString(parts[2])
	if err != nil {
		return errInvalidSegment
	}
	mac := hmac.New(sha256.New, key)
	if _, err := mac.Write([]byte(signingString)); err != nil {
		return fmt.Errorf("jwtutil: sign: %w", err)
	}
	expected := mac.Sum(nil)
	if !hmac.Equal(signature, expected) {
		return errInvalidToken
	}
	payload, err := base64.RawURLEncoding.DecodeString(parts[1])
	if err != nil {
		return errInvalidSegment
	}
	if err := json.Unmarshal(payload, dest); err != nil {
		return fmt.Errorf("jwtutil: decode claims: %w", err)
	}
	return nil
}
