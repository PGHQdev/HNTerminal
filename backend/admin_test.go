package main

import (
	"strings"
	"testing"
	"time"
)

func TestAdminSessionRoundTrips(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	token := mintAdminSession("hunter2", now.Add(adminSessionTTL))
	if !validAdminSession("hunter2", token, now) {
		t.Fatal("a freshly minted token must validate")
	}
}

func TestAdminSessionRejectsBadTokens(t *testing.T) {
	now := time.Unix(1_700_000_000, 0)
	good := mintAdminSession("hunter2", now.Add(adminSessionTTL))
	// flipMAC changes one character of the signature. Mutating toward a fixed
	// character would be a no-op whenever the MAC already carries it there.
	flipMAC := func(token string) string {
		exp, sig, _ := strings.Cut(token, ".")
		if sig[0] == '0' {
			return exp + ".1" + sig[1:]
		}
		return exp + ".0" + sig[1:]
	}

	cases := map[string]struct {
		secret string
		token  string
		at     time.Time
	}{
		"wrong secret":       {"letmein", good, now},
		"empty":              {"hunter2", "", now},
		"no separator":       {"hunter2", "9999999999", now},
		"tampered mac":       {"hunter2", flipMAC(good), now},
		"tampered expiry":    {"hunter2", "9999999999." + good[len(good)-64:], now},
		"non-numeric expiry": {"hunter2", "later." + adminSessionMAC("hunter2", "later"), now},
		"expired":            {"hunter2", good, now.Add(adminSessionTTL + time.Second)},
	}
	for name, c := range cases {
		if validAdminSession(c.secret, c.token, c.at) {
			t.Errorf("%s: token must be rejected", name)
		}
	}
}
