package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"errors"

	"github.com/jackc/pgx/v5"
)

var errNoTokenKey = errors.New("TOKEN_ENCRYPTION_KEY not configured")

var errNoToken = errors.New("no token stored")

// tokens é montado no main a partir da config; pgStore o usa nas operações de token.
var tokens tokenCipher

// tokenCipher cifra com AES-256-GCM; nonce de 12 bytes vai na frente do texto cifrado.
type tokenCipher struct{ key []byte }

func (c tokenCipher) gcm() (cipher.AEAD, error) {
	if c.key == nil {
		return nil, errNoTokenKey
	}
	b, err := aes.NewCipher(c.key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCM(b)
}

// aad amarra o texto cifrado ao par usuário/provider, impedindo copiá-lo para outra linha.
func aad(userID, provider string) []byte { return []byte(userID + ":" + provider) }

func (c tokenCipher) seal(userID, provider, plain string) ([]byte, error) {
	g, err := c.gcm()
	if err != nil {
		return nil, err
	}
	nonce := make([]byte, g.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return nil, err
	}
	return g.Seal(nonce, nonce, []byte(plain), aad(userID, provider)), nil
}

func (c tokenCipher) open(userID, provider string, data []byte) (string, error) {
	g, err := c.gcm()
	if err != nil {
		return "", err
	}
	if len(data) < g.NonceSize() {
		return "", errors.New("ciphertext too short")
	}
	n := g.NonceSize()
	plain, err := g.Open(nil, data[:n], data[n:], aad(userID, provider))
	return string(plain), err
}

func (s pgStore) setToken(ctx context.Context, userID, provider, token string) error {
	if token == "" {
		return errors.New("empty token")
	}
	ct, err := tokens.seal(userID, provider, token)
	if err != nil {
		return err
	}
	_, err = s.pool.Exec(ctx, `
		INSERT INTO user_tokens (user_id, provider, ciphertext) VALUES ($1, $2, $3)
		ON CONFLICT (user_id, provider) DO UPDATE SET ciphertext = EXCLUDED.ciphertext, updated_at = now()`,
		userID, provider, ct)
	return err
}

func (s pgStore) token(ctx context.Context, userID, provider string) (string, error) {
	var ct []byte
	err := s.pool.QueryRow(ctx, `SELECT ciphertext FROM user_tokens WHERE user_id = $1 AND provider = $2`, userID, provider).Scan(&ct)
	if errors.Is(err, pgx.ErrNoRows) {
		return "", errNoToken
	}
	if err != nil {
		return "", err
	}
	return tokens.open(userID, provider, ct)
}

func (s pgStore) deleteToken(ctx context.Context, userID, provider string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM user_tokens WHERE user_id = $1 AND provider = $2`, userID, provider)
	return err
}
