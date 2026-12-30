package sites

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"time"

	access "simplehost/access/core"
	"simplehost/core/web"
)

// passcodeKeys are derived from PASSCODE_ENC_KEY: the cipher that seals
// passcodes and the site cookie MAC key. Copied from the old
// host/access/passcode_keys.go so stored passcodes and remembered unlocks
// keep working.
type passcodeKeys struct {
	AEAD   cipher.AEAD // nil: PASSCODE_ENC_KEY unset
	MACKey []byte
}

func (k *passcodeKeys) set(b64 string) error {
	b64 = strings.TrimSpace(b64)
	if b64 == "" {
		return nil
	}
	key, err := base64.StdEncoding.DecodeString(b64)
	if err != nil || len(key) != 32 {
		return errors.New("PASSCODE_ENC_KEY must be 32 random bytes in base64 (openssl rand -base64 32)")
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return err
	}
	aead, err := cipher.NewGCM(block)
	if err != nil {
		return err
	}
	mac := hmac.New(sha256.New, key)
	mac.Write([]byte("simple-host passcode unlock cookie v1"))
	k.AEAD, k.MACKey = aead, mac.Sum(nil)
	return nil
}

// SealPasscode encrypts a passcode for the sites.passcode_enc column.
func (s *Sites) SealPasscode(siteID, code string) ([]byte, error) {
	return s.seal([]byte("site:"+siteID), code)
}

// OpenPasscode decrypts a site's passcode, so the owner can see it again.
func (s *Sites) OpenPasscode(site *Site) (string, error) {
	return s.open([]byte("site:"+site.ID), site.PasscodeEnc)
}

// Seal encrypts a small secret a product keeps (a webhook's signing
// secret) with the service's passcode key. label names what it is for
// ("hook:<id>"): Open needs the same label, so one sealed secret never
// opens as another, nor as a passcode.
func (s *Sites) Seal(label, secret string) ([]byte, error) {
	return s.seal([]byte("sealed:"+label), secret)
}

// Open decrypts what Seal sealed under label.
func (s *Sites) Open(label string, sealed []byte) (string, error) {
	return s.open([]byte("sealed:"+label), sealed)
}

func (s *Sites) seal(label []byte, secret string) ([]byte, error) {
	if s.keys.AEAD == nil {
		return nil, errNoKey
	}
	nonce := make([]byte, s.keys.AEAD.NonceSize())
	rand.Read(nonce)
	return s.keys.AEAD.Seal(nonce, nonce, []byte(secret), label), nil
}

func (s *Sites) open(label, sealed []byte) (string, error) {
	if s.keys.AEAD == nil {
		return "", errNoKey
	}
	n := s.keys.AEAD.NonceSize()
	if len(sealed) < n+s.keys.AEAD.Overhead() {
		return "", errors.New("the stored secret cannot be opened")
	}
	pt, err := s.keys.AEAD.Open(nil, sealed[:n], sealed[n:], label)
	return string(pt), err
}

// SetUnlocked remembers in this browser, on this host, that the right
// passcode was given. It ends when the passcode or its generation changes.
func (s *Sites) SetUnlocked(w http.ResponseWriter, r *http.Request, site *Site) {
	s.setSiteCookie(w, r, "pass", site.ID, site.PasscodeGen, 400*24*time.Hour)
}

// Unlocked reports whether this browser gave the site's current passcode.
func (s *Sites) Unlocked(r *http.Request, site *Site) bool {
	return s.hasSiteCookie(r, "pass", site.ID, site.PasscodeGen)
}

// SetSpamChecked remembers a passed spam check on this site and host for a day.
func (s *Sites) SetSpamChecked(w http.ResponseWriter, r *http.Request, site *Site) {
	s.setSiteCookie(w, r, "check", site.ID, 0, 24*time.Hour)
}

// SpamChecked is the check this browser passed on the site, or "".
func (s *Sites) SpamChecked(r *http.Request, site *Site) string {
	if !s.hasSiteCookie(r, "check", site.ID, 0) {
		return ""
	}
	return access.Cookie(r, siteCookieName("check", site.ID))
}

func siteCookieName(kind, siteID string) string {
	sum := sha256.Sum256([]byte(siteID))
	return "sh_" + kind + "_" + hex.EncodeToString(sum[:8])
}

func (s *Sites) siteCookieValue(kind, siteID, host string, exp int64, gen int) string {
	m := hmac.New(sha256.New, s.keys.MACKey)
	if kind != "pass" { // Keep existing passcode cookies valid.
		fmt.Fprintf(m, "%s|", kind)
	}
	fmt.Fprintf(m, "v1|%s|%s|%d|%d", siteID, host, exp, gen)
	return fmt.Sprintf("v1.%d.%d.%s", exp, gen, base64.RawURLEncoding.EncodeToString(m.Sum(nil)))
}

func (s *Sites) setSiteCookie(w http.ResponseWriter, r *http.Request, kind, siteID string, gen int, life time.Duration) {
	if s.keys.MACKey == nil {
		return
	}
	exp := time.Now().Add(life).Unix()
	value := s.siteCookieValue(kind, siteID, web.Host(r), exp, gen)
	access.SetCookie(w, r, siteCookieName(kind, siteID), value, life)
}

func (s *Sites) hasSiteCookie(r *http.Request, kind, siteID string, gen int) bool {
	if s.keys.MACKey == nil {
		return false
	}
	value := access.Cookie(r, siteCookieName(kind, siteID))
	parts := strings.Split(value, ".")
	if len(parts) != 4 {
		return false
	}
	exp, err := strconv.ParseInt(parts[1], 10, 64)
	if err != nil || exp <= time.Now().Unix() {
		return false
	}
	want := s.siteCookieValue(kind, siteID, web.Host(r), exp, gen)
	return hmac.Equal([]byte(value), []byte(want))
}
