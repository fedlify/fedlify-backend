package jwtutil

import "testing"

func TestSignAndParse(t *testing.T) {
	claims := map[string]interface{}{"sub": "user-1", "exp": 123}
	token, err := SignHS256(claims, []byte("secret"))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	var parsed struct {
		Subject string `json:"sub"`
		Exp     int    `json:"exp"`
	}
	if err := ParseHS256(token, &parsed, []byte("secret")); err != nil {
		t.Fatalf("parse: %v", err)
	}
	if parsed.Subject != "user-1" || parsed.Exp != 123 {
		t.Fatalf("unexpected claims: %+v", parsed)
	}
}

func TestParseHS256RejectsTamper(t *testing.T) {
	claims := map[string]interface{}{"sub": "user-1"}
	token, err := SignHS256(claims, []byte("secret"))
	if err != nil {
		t.Fatalf("sign: %v", err)
	}
	tampered := token + "extra"
	var parsed map[string]interface{}
	if err := ParseHS256(tampered, &parsed, []byte("secret")); err == nil {
		t.Fatal("expected error for tampered token")
	}
}
