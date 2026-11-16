package config

import (
	"fmt"
	"os"
	"strings"
	"time"
)

type Config struct {
	Addr, DatabaseURL, JWTSecret string
	JWTTTL                       time.Duration
}

func Load() (Config, error) {
	c := Config{Addr: os.Getenv("HTTP_ADDR"), DatabaseURL: os.Getenv("DATABASE_URL"), JWTSecret: os.Getenv("JWT_SECRET"), JWTTTL: time.Hour}
	if c.Addr == "" {
		c.Addr = "127.0.0.1:8080"
	}
	if c.DatabaseURL == "" {
		return c, fmt.Errorf("задайте DATABASE_URL")
	}
	if len(c.JWTSecret) < 32 || strings.Contains(c.JWTSecret, "REPLACE_") {
		return c, fmt.Errorf("JWT_SECRET должен содержать случайный секрет длиной минимум 32 байта")
	}
	if v := os.Getenv("JWT_TTL"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Minute || d > 24*time.Hour {
			return c, fmt.Errorf("JWT_TTL должен быть от 1m до 24h")
		}
		c.JWTTTL = d
	}
	return c, nil
}
