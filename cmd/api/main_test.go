package main

import (
	"strings"
	"testing"
)

func TestRunDatabaseUnavailable(t *testing.T) {
	// Порт 1 не используется PostgreSQL. Сообщение не должно раскрывать DSN/секреты.
	t.Setenv("DATABASE_URL", "postgres://private-user:private-password@127.0.0.1:1/unavailable?connect_timeout=1")
	t.Setenv("JWT_SECRET", strings.Repeat("s", 32))
	t.Setenv("JWT_TTL", "1h")
	err := run()
	if err == nil {
		t.Fatal("ожидалась ошибка подключения")
	}
	if !strings.Contains(err.Error(), "PostgreSQL") || strings.Contains(err.Error(), "private-") {
		t.Fatalf("небезопасное сообщение: %v", err)
	}
}
