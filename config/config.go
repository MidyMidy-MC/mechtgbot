package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// Config is the root YAML configuration.
type Config struct {
	Telegram    TelegramConfig    `yaml:"telegram"`
	SarcasmFile string            `yaml:"sarcasm_file"`
	Streams     []StreamConfig    `yaml:"streams"`
	Units       map[string]string `yaml:"units"`
	Weapons     map[string]string `yaml:"weapons"`
}

// TelegramConfig controls how messages are sent to Telegram.
type TelegramConfig struct {
	APIBase             string  `yaml:"api_base"`
	ChatID              int64   `yaml:"chat_id"`
	TokenEnv            string  `yaml:"token_env"`
	Proxy               string  `yaml:"proxy"`
	Retry               int     `yaml:"retry"`
	SendIntervalSeconds float64 `yaml:"send_interval_seconds"`
}

// StreamConfig describes one SSE kill stream.
type StreamConfig struct {
	Name      string `yaml:"name"`
	URL       string `yaml:"url"`
	VerifyTLS *bool  `yaml:"verify_tls"`
}

// TLSVerify reports whether TLS certificates should be verified.
// It defaults to true when verify_tls is omitted.
func (s StreamConfig) TLSVerify() bool {
	return s.VerifyTLS == nil || *s.VerifyTLS
}

// SendInterval returns the configured minimum interval between messages.
func (c TelegramConfig) SendInterval() time.Duration {
	return time.Duration(c.SendIntervalSeconds * float64(time.Second))
}

// Load reads, defaults, and validates the YAML config at path.
func Load(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config %s: %w", path, err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse config %s: %w", path, err)
	}

	applyDefaults(&cfg)
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

func applyDefaults(cfg *Config) {
	cfg.Telegram.APIBase = strings.TrimRight(cfg.Telegram.APIBase, "/")
	if cfg.Telegram.APIBase == "" {
		cfg.Telegram.APIBase = "https://tgapi.wetofu.me"
	}
	if cfg.Telegram.TokenEnv == "" {
		cfg.Telegram.TokenEnv = "TELEGRAM_BOT_TOKEN"
	}
	if cfg.Telegram.Retry <= 0 {
		cfg.Telegram.Retry = 3
	}
	if cfg.Telegram.SendIntervalSeconds <= 0 {
		cfg.Telegram.SendIntervalSeconds = 1.2
	}
	if cfg.SarcasmFile == "" {
		cfg.SarcasmFile = "sarcasm.yaml"
	}
}

// Validate checks required fields and stream uniqueness.
func (c *Config) Validate() error {
	if c.Telegram.ChatID == 0 {
		return fmt.Errorf("telegram.chat_id is required")
	}
	if len(c.Streams) == 0 {
		return fmt.Errorf("at least one stream is required")
	}

	seen := make(map[string]struct{}, len(c.Streams))
	for i, s := range c.Streams {
		if strings.TrimSpace(s.Name) == "" {
			return fmt.Errorf("streams[%d].name is required", i)
		}
		if strings.TrimSpace(s.URL) == "" {
			return fmt.Errorf("streams[%d].url is required", i)
		}
		if _, ok := seen[s.Name]; ok {
			return fmt.Errorf("duplicate stream name %q", s.Name)
		}
		seen[s.Name] = struct{}{}
	}
	return nil
}

// ResolvePath resolves file relative to the directory containing configPath.
func ResolvePath(configPath, file string) string {
	if filepath.IsAbs(file) {
		return file
	}
	return filepath.Join(filepath.Dir(configPath), file)
}

// LoadToken reads the bot token from the named environment variable.
func LoadToken(envName string) (string, error) {
	tok := strings.TrimSpace(os.Getenv(envName))
	if tok == "" {
		return "", fmt.Errorf("environment variable %s is not set", envName)
	}
	return tok, nil
}

type sarcasmFile struct {
	Sarcasms []string `yaml:"sarcasms"`
}

// LoadSarcasms loads the YAML sarcasm list. The top-level key must be "sarcasms".
func LoadSarcasms(path string) ([]string, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read sarcasm file %s: %w", path, err)
	}

	var f sarcasmFile
	if err := yaml.Unmarshal(data, &f); err != nil {
		return nil, fmt.Errorf("parse sarcasm file %s: %w", path, err)
	}

	out := make([]string, 0, len(f.Sarcasms))
	for _, s := range f.Sarcasms {
		s = strings.TrimSpace(s)
		if s != "" {
			out = append(out, s)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("sarcasm file %s has no entries under 'sarcasms'", path)
	}
	return out, nil
}
