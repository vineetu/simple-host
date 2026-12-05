package main

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"

	"simplehost/cmd/shared-copy"
)

// oldSeal opens what the old server sealed with PASSCODE_ENC_KEY: a
// webhook's secrets, "enc1:" + base64(nonce | AES-GCM) bound to
// "notification:<id>" (a value without the prefix is an older plain one).
type oldSeal struct{ aead cipher.AEAD }

func newOldSeal(b64 string) (*oldSeal, error) {
	key, err := base64.StdEncoding.DecodeString(strings.TrimSpace(b64))
	if err != nil || len(key) != 32 {
		return nil, errors.New("PASSCODE_ENC_KEY must be 32 bytes in base64")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	aead, err := cipher.NewGCM(block)
	return &oldSeal{aead}, err
}

func (s *oldSeal) open(label, stored string) (string, error) {
	encoded, ok := strings.CutPrefix(stored, "enc1:")
	if !ok {
		return stored, nil
	}
	raw, err := base64.StdEncoding.DecodeString(encoded)
	n := s.aead.NonceSize()
	if err != nil || len(raw) < n+s.aead.Overhead() {
		return "", errors.New("an old sealed value does not read")
	}
	plain, err := s.aead.Open(nil, raw[:n], raw[n:], []byte("notification:"+label))
	return string(plain), err
}

// hooks is every active webhook on a carried site (old site_notifications).
const hooks = `site_notifications WHERE kind = 'webhook' AND COALESCE(state, 'active') = 'active' AND site_id IN {copied}`

func (r *runner) hooks(ctx context.Context, write bool) ([]sharedcopy.Row, error) {
	old, err := sharedcopy.Query(ctx, r.Old, r.SQL(`SELECT id, site_id::text, url, events::text, COALESCE(storage, ''), COALESCE(label, ''),
		COALESCE(secret, ''),
		COALESCE(created_at, {never})::text
		FROM `+hooks+` ORDER BY id`))
	if err != nil {
		return nil, err
	}
	have := map[string]sql.NullString{}
	rows, err := sharedcopy.Query(ctx, r.New, `SELECT id, secret::text FROM hack_site_hooks`)
	if err != nil {
		return nil, err
	}
	for _, x := range rows {
		have[x[0].String] = x[1]
	}
	var out []sharedcopy.Row
	for _, x := range old {
		id := x[0].String
		if x[6].String == "" {
			r.Note("webhook not carried", x[1].String, "webhook %s has no signing secret", id)
			continue
		}
		secret, err := r.sealHook(id, x[6].String, have[id], write)
		if err != nil {
			return nil, err
		}
		out = append(out, sharedcopy.Row{x[0], x[1], x[2], x[3], x[4], x[5], secret, sharedcopy.Text("0"), x[7]})
	}
	return out, nil
}

// Keep an existing ciphertext when it already holds the same secret.
func (r *runner) sealHook(id, stored string, now sql.NullString, write bool) (sql.NullString, error) {
	label := "hook:" + id
	plain, err := r.seal.open(id, stored)
	if err != nil {
		return sql.NullString{}, fmt.Errorf("webhook %s: %w", id, err)
	}
	if now.Valid {
		if b, err := hex.DecodeString(strings.TrimPrefix(now.String, `\x`)); err == nil {
			if got, err := r.Sites.Open(label, b); err == nil && got == plain {
				return now, nil
			}
		}
	}
	if !write {
		return sharedcopy.Text("(not this secret)"), nil
	}
	b, err := r.Sites.Seal(label, plain)
	return sharedcopy.Text(`\x` + hex.EncodeToString(b)), err
}
