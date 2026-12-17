package main

import (
	"bytes"
	"encoding/base64"
	"errors"
	"testing"
)

func testKey(b byte) []byte { return bytes.Repeat([]byte{b}, 32) }

func TestTokenCipher(t *testing.T) {
	c := tokenCipher{key: testKey(1)}
	a, err := c.seal("u1", "xbox", "secret")
	if err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(a, []byte("secret")) {
		t.Fatal("plaintext leaked")
	}
	if got, err := c.open("u1", "xbox", a); err != nil || got != "secret" {
		t.Fatalf("roundtrip: %q %v", got, err)
	}
	b, _ := c.seal("u1", "xbox", "secret")
	if bytes.Equal(a, b) {
		t.Fatal("same ciphertext twice")
	}
	if _, err := (tokenCipher{key: testKey(2)}).open("u1", "xbox", a); err == nil {
		t.Fatal("wrong key accepted")
	}
	if _, err := c.open("u2", "xbox", a); err == nil {
		t.Fatal("other user accepted")
	}
	if _, err := c.open("u1", "ra", a); err == nil {
		t.Fatal("other provider accepted")
	}
	if _, err := c.open("u1", "xbox", a[:5]); err == nil {
		t.Fatal("short data accepted")
	}
}

func TestTokenCipherNoKey(t *testing.T) {
	if _, err := (tokenCipher{}).seal("u", "p", "x"); !errors.Is(err, errNoTokenKey) {
		t.Fatalf("got %v", err)
	}
	if _, err := (tokenCipher{}).open("u", "p", nil); !errors.Is(err, errNoTokenKey) {
		t.Fatalf("got %v", err)
	}
}

func TestLoadConfigTokenKey(t *testing.T) {
	load := func(v string) (config, error) {
		return loadConfig(func(k string) string { return map[string]string{"DATABASE_URL": "x", "TOKEN_ENCRYPTION_KEY": v}[k] })
	}
	if c, err := load(""); err != nil || c.tokenKey != nil {
		t.Fatalf("empty: %v", err)
	}
	if c, err := load(base64.StdEncoding.EncodeToString(testKey(1))); err != nil || len(c.tokenKey) != 32 {
		t.Fatalf("valid: %v", err)
	}
	for _, bad := range []string{"!!!", "QUFB"} {
		if _, err := load(bad); err == nil {
			t.Errorf("%q accepted", bad)
		}
	}
}
