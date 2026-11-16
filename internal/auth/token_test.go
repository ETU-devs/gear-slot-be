package auth

import (
	"strings"
	"testing"
	"time"
)

func TestTokenRoundTrip(t *testing.T) {
	tokens := Tokens{Secret: strings.Repeat("s", 32), TTL: time.Hour}
	raw, id, _, err := tokens.Issue(42)
	if err != nil {
		t.Fatal(err)
	}
	claims, userID, err := tokens.Parse(raw)
	if err != nil || userID != 42 || claims.ID != id {
		t.Fatal("не удалось проверить выданный токен")
	}
	tokens.Secret = strings.Repeat("x", 32)
	if _, _, err := tokens.Parse(raw); err == nil {
		t.Fatal("принята неверная подпись")
	}
	tokens.TTL = -time.Hour
	raw, _, _, err = tokens.Issue(42)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := tokens.Parse(raw); err == nil {
		t.Fatal("принят истёкший токен")
	}
}
