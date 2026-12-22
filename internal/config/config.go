package config

import "os"

type Config struct {
	DatabaseURL   string
	Port          string
	Vulnerable    bool
	LabFlag       string
	SessionSecret string
}

func Load() Config {
	return Config{
		DatabaseURL:   env("DATABASE_URL", "postgres://sqli_lab:sqli_lab_dev_password@db:5432/sqli_lab?sslmode=disable"),
		Port:          env("PORT", "5000"),
		Vulnerable:    env("VULNERABLE", "1") == "1",
		LabFlag:       env("LAB_FLAG", "FLAG{second_order_sql_injection_demo}"),
		SessionSecret: env("SESSION_SECRET", "local-only-change-me"),
	}
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
