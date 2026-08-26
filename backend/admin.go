package main

// The admin dashboard is a single server-rendered page behind one shared
// password. It lives under /api/admin because Caddy proxies only /api/*, and
// because the service worker's navigation fallback denylists that prefix; a
// page at /admin would be answered from the precached SPA shell instead.

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"strconv"
	"strings"
	"time"
)

const (
	adminSessionCookie = "admin_session"
	adminSessionTTL    = 12 * time.Hour
)

// adminSessionMAC keys the signature on sha256(secret), so rotating ADMIN_PWD
// invalidates every live session and no second secret has to be configured.
func adminSessionMAC(secret, expiry string) string {
	key := sha256.Sum256([]byte(secret))
	mac := hmac.New(sha256.New, key[:])
	mac.Write([]byte(expiry))
	return hex.EncodeToString(mac.Sum(nil))
}

// mintAdminSession returns "<expiry-unix>.<hex mac>". The MAC covers the
// expiry, so a client cannot extend its own session.
func mintAdminSession(secret string, expiry time.Time) string {
	exp := strconv.FormatInt(expiry.Unix(), 10)
	return exp + "." + adminSessionMAC(secret, exp)
}

func validAdminSession(secret, value string, now time.Time) bool {
	exp, sig, ok := strings.Cut(value, ".")
	if !ok {
		return false
	}
	if !hmac.Equal([]byte(sig), []byte(adminSessionMAC(secret, exp))) {
		return false
	}
	unix, err := strconv.ParseInt(exp, 10, 64)
	if err != nil {
		return false
	}
	return now.Unix() < unix
}
