package config

import (
	"os"
	"path/filepath"
	"testing"
)

func writeTemp(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
	return path
}

func TestLoadConfigDefaults(t *testing.T) {
	path := writeTemp(t, "config.yaml", `telegram:
  chat_id: -123
streams:
  - name: nic
    url: "http://example.invalid/events/kills"
`)

	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Telegram.APIBase != "https://tgapi.wetofu.me" {
		t.Fatalf("api_base = %q", cfg.Telegram.APIBase)
	}
	if cfg.Telegram.TokenEnv != "TELEGRAM_BOT_TOKEN" {
		t.Fatalf("token_env = %q", cfg.Telegram.TokenEnv)
	}
	if cfg.Telegram.Retry != 3 {
		t.Fatalf("retry = %d", cfg.Telegram.Retry)
	}
	if cfg.Telegram.SendIntervalSeconds != 1.2 {
		t.Fatalf("send_interval_seconds = %v", cfg.Telegram.SendIntervalSeconds)
	}
	if cfg.SarcasmFile != "sarcasm.yaml" {
		t.Fatalf("sarcasm_file = %q", cfg.SarcasmFile)
	}
	if !cfg.Streams[0].TLSVerify() {
		t.Fatal("verify_tls should default to true")
	}
}

func TestLoadConfigVerifyTLSFalse(t *testing.T) {
	path := writeTemp(t, "config.yaml", `telegram:
  chat_id: -123
streams:
  - name: nic
    url: "http://example.invalid/events/kills"
    verify_tls: false
`)
	cfg, err := Load(path)
	if err != nil {
		t.Fatalf("Load() error: %v", err)
	}
	if cfg.Streams[0].TLSVerify() {
		t.Fatal("verify_tls=false was not honored")
	}
}

func TestLoadConfigRejectsMissingChatID(t *testing.T) {
	path := writeTemp(t, "config.yaml", `streams:
  - name: nic
    url: "http://example.invalid/events/kills"
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for missing chat_id")
	}
}

func TestLoadConfigRejectsNoStreams(t *testing.T) {
	path := writeTemp(t, "config.yaml", `telegram:
  chat_id: -123
`)
	if _, err := Load(path); err == nil {
		t.Fatal("expected error for no streams")
	}
}

func TestResolvePath(t *testing.T) {
	got := ResolvePath("/etc/mech/config.yaml", "sarcasm.yaml")
	if got != "/etc/mech/sarcasm.yaml" {
		t.Fatalf("ResolvePath() = %q", got)
	}
	if got := ResolvePath("/etc/mech/config.yaml", "/tmp/s.yaml"); got != "/tmp/s.yaml" {
		t.Fatalf("ResolvePath() absolute = %q", got)
	}
}

func TestLoadSarcasms(t *testing.T) {
	path := writeTemp(t, "sarcasm.yaml", `sarcasms:
  - "真弱鸡啊……"
  - "行不行啊？"
`)
	got, err := LoadSarcasms(path)
	if err != nil {
		t.Fatalf("LoadSarcasms() error: %v", err)
	}
	if len(got) != 2 || got[0] != "真弱鸡啊……" || got[1] != "行不行啊？" {
		t.Fatalf("LoadSarcasms() = %#v", got)
	}
}

func TestLoadSarcasmsRejectsEmpty(t *testing.T) {
	path := writeTemp(t, "sarcasm.yaml", "sarcasms: []\n")
	if _, err := LoadSarcasms(path); err == nil {
		t.Fatal("expected error for empty sarcasm list")
	}
}
