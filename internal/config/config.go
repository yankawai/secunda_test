package config

import (
	"errors"
	"os"
	"strconv"
	"time"

	"gopkg.in/yaml.v3"
)

type Config struct {
	HTTP      HTTPConfig      `yaml:"http"`
	Database  DatabaseConfig  `yaml:"database"`
	Redis     RedisConfig     `yaml:"redis"`
	Auth      AuthConfig      `yaml:"auth"`
	RateLimit RateLimitConfig `yaml:"rate_limit"`
	Email     EmailConfig     `yaml:"email"`
}

type HTTPConfig struct {
	Address string `yaml:"address"`
}

type DatabaseConfig struct {
	DSN             string        `yaml:"dsn"`
	MaxOpenConns    int           `yaml:"max_open_conns"`
	MaxIdleConns    int           `yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime"`
}

type RedisConfig struct {
	Address  string `yaml:"address"`
	Password string `yaml:"password"`
	DB       int    `yaml:"db"`
}

type AuthConfig struct {
	JWTSecret string        `yaml:"jwt_secret"`
	TokenTTL  time.Duration `yaml:"token_ttl"`
}

type RateLimitConfig struct {
	RequestsPerMinute int `yaml:"requests_per_minute"`
}

type EmailConfig struct {
	Endpoint        string        `yaml:"endpoint"`
	Timeout         time.Duration `yaml:"timeout"`
	CircuitFailures int           `yaml:"circuit_failures"`
	CircuitCooldown time.Duration `yaml:"circuit_cooldown"`
}

func Load(path string) (Config, error) {
	cfg := defaults()
	if path != "" {
		raw, err := os.ReadFile(path)
		if err != nil {
			return Config{}, err
		}
		if err := yaml.Unmarshal(raw, &cfg); err != nil {
			return Config{}, err
		}
	}
	applyEnv(&cfg)
	return cfg, cfg.Validate()
}

func defaults() Config {
	return Config{
		HTTP: HTTPConfig{Address: ":8080"},
		Database: DatabaseConfig{
			MaxOpenConns:    25,
			MaxIdleConns:    10,
			ConnMaxLifetime: 30 * time.Minute,
		},
		Redis: RedisConfig{Address: "localhost:6379"},
		Auth:  AuthConfig{TokenTTL: 24 * time.Hour},
		RateLimit: RateLimitConfig{
			RequestsPerMinute: 100,
		},
		Email: EmailConfig{
			Timeout:         2 * time.Second,
			CircuitFailures: 3,
			CircuitCooldown: 30 * time.Second,
		},
	}
}

func applyEnv(cfg *Config) {
	if value := os.Getenv("HTTP_ADDR"); value != "" {
		cfg.HTTP.Address = value
	}
	if value := os.Getenv("DB_DSN"); value != "" {
		cfg.Database.DSN = value
	}
	if value := os.Getenv("REDIS_ADDR"); value != "" {
		cfg.Redis.Address = value
	}
	if value := os.Getenv("REDIS_PASSWORD"); value != "" {
		cfg.Redis.Password = value
	}
	if value := os.Getenv("REDIS_DB"); value != "" {
		if parsed, err := strconv.Atoi(value); err == nil {
			cfg.Redis.DB = parsed
		}
	}
	if value := os.Getenv("JWT_SECRET"); value != "" {
		cfg.Auth.JWTSecret = value
	}
	if value := os.Getenv("EMAIL_ENDPOINT"); value != "" {
		cfg.Email.Endpoint = value
	}
}

func (c Config) Validate() error {
	if c.Database.DSN == "" {
		return errors.New("database dsn is required")
	}
	if c.Auth.JWTSecret == "" || c.Auth.JWTSecret == "replace-with-env-secret" {
		return errors.New("secure jwt secret is required")
	}
	if c.Redis.Address == "" {
		return errors.New("redis address is required")
	}
	if c.RateLimit.RequestsPerMinute <= 0 {
		return errors.New("rate limit must be positive")
	}
	return nil
}
