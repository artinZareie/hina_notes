package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type LaunchMode string

const (
	ProductionLaunchMode LaunchMode = "release"
	DebugLaunchMode      LaunchMode = "debug"
)

func (lm LaunchMode) IsValid() bool {
	return lm == ProductionLaunchMode || lm == DebugLaunchMode
}

func (lm LaunchMode) String() string {
	return string(lm)
}

func ParseLaunchMode(s string) (LaunchMode, error) {
	lm := LaunchMode(s)
	if !lm.IsValid() {
		return "", fmt.Errorf("invalid mode %q (want %q or %q)", s, ProductionLaunchMode, DebugLaunchMode)
	}
	return lm, nil
}

type ServerConfig struct {
	Port    string
	BaseUrl string
}

type DatabaseConnectionConfig struct {
	DbUrl    string
	User     string
	Password string
}

type RedisConfig struct {
	Addr     string
	Username string
	Password string
	Secret   string
	DB       int
}

type MailConfig struct {
	Host       string
	Port       int
	Username   string
	Password   string
	From       string
	Encryption string
}

type LLMConfig struct {
	APIKey    string
	BaseURL   string
	Model     string
	Timeout   time.Duration
	MaxTokens int
}

type Config struct {
	Mode                 LaunchMode
	ServerArgs           ServerConfig
	DatabaseArgs         DatabaseConnectionConfig
	RedisArgs            RedisConfig
	MailArgs             MailConfig
	LLMArgs              LLMConfig
	FrontendUrl          string
	TOTPEncryptionKey    string
	TermsVersion         string
	VerificationTokenTTL time.Duration
}

func GetEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}

	return fallback
}

func GetEnvInt(key string, fallback int) int {
	raw := GetEnv(key, "")
	if raw == "" {
		return fallback
	}
	v, err := strconv.Atoi(raw)
	if err != nil {
		return fallback
	}
	return v
}

func LoadConfig() (Config, error) {
	port := GetEnv("port", "8080")
	base_url := GetEnv("base_url", "localhost")
	mode, err := ParseLaunchMode(GetEnv("mode", "debug"))
	db_url := GetEnv("db_url", "localhost")

	if err != nil {
		mode, _ = ParseLaunchMode("debug")
	}

	mailPort := GetEnvInt("mail_port", 1025)
	redisDB := GetEnvInt("redis_db", 0)
	llmTimeoutSec := GetEnvInt("llm_timeout_seconds", 60)
	if llmTimeoutSec <= 0 {
		llmTimeoutSec = 60
	}
	llmMaxTokens := GetEnvInt("llm_max_tokens", 1024)
	if llmMaxTokens < 0 {
		llmMaxTokens = 1024
	}
	verifyTTLHours := GetEnvInt("verification_token_ttl_hours", 24)
	if verifyTTLHours <= 0 {
		verifyTTLHours = 24
	}

	cfg := Config{
		Mode: mode,
		ServerArgs: ServerConfig{
			Port:    port,
			BaseUrl: base_url,
		},
		DatabaseArgs: DatabaseConnectionConfig{
			DbUrl:    db_url,
			User:     GetEnv("db_user", ""),
			Password: GetEnv("db_password", ""),
		},
		RedisArgs: RedisConfig{
			Addr:     GetEnv("redis_addr", "localhost:6379"),
			Username: GetEnv("redis_username", ""),
			Password: GetEnv("redis_password", ""),
			Secret:   os.Getenv("session_secret"),
			DB:       redisDB,
		},
		MailArgs: MailConfig{
			Host:       GetEnv("mail_host", "localhost"),
			Port:       mailPort,
			Username:   GetEnv("mail_username", ""),
			Password:   GetEnv("mail_password", ""),
			From:       GetEnv("mail_from", "noreply@hina.local"),
			Encryption: GetEnv("mail_encryption", "none"),
		},
		LLMArgs: LLMConfig{
			APIKey:    GetEnv("openapi_key", ""),
			BaseURL:   GetEnv("openapi_url", "https://api.metisai.ir"),
			Model:     GetEnv("llm_model", "deepseek-flash"),
			Timeout:   time.Duration(llmTimeoutSec) * time.Second,
			MaxTokens: llmMaxTokens,
		},
		FrontendUrl:          GetEnv("frontend_url", "localhost:8080"),
		TOTPEncryptionKey:    GetEnv("totp_encryption_key", ""),
		TermsVersion:         GetEnv("terms_version", "1.0.0"),
		VerificationTokenTTL: time.Duration(verifyTTLHours) * time.Hour,
	}

	if _, err := strconv.Atoi(port); err != nil {
		return Config{}, fmt.Errorf("PORT must be a number, got %q", port)
	}

	return cfg, nil
}
