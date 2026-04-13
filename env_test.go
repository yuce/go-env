package tickleenv_test

import (
	env "codeberg.org/yuce/go-tickle-env"
	"os"
	"testing"
)

func TestLoad_FileExists(t *testing.T) {
	type Config struct {
		APIKey string `env:"API_KEY"`
		Port   int    `env:"PORT"`
	}
	// Create a temporary tickle file
	// TODO: path must point to a temporary file
	path := ".test.env.tkl"
	content := `API_KEY: "file_key"
PORT: 8080`
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
	defer os.Remove(path)
	// Set env var to ensure it's ignored
	os.Setenv("API_KEY", "env_key")
	os.Setenv("PORT", "7000")
	defer os.Unsetenv("API_KEY")
	defer os.Unsetenv("PORT")
	var cfg Config
	err = env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if cfg.APIKey != "file_key" {
		t.Errorf("expected APIKey 'file_key', got '%s'", cfg.APIKey)
	}
	if cfg.Port != 8080 {
		t.Errorf("expected Port 8080, got %d", cfg.Port)
	}
}

func TestLoad_FileDoesNotExist(t *testing.T) {
	type Config struct {
		APIKey string `env:"API_KEY"`
		Port   int    `env:"PORT"`
	}
	path := ".nonexistent.tkl"
	// Ensure file does not exist
	os.Remove(path)
	// Set env vars
	os.Setenv("API_KEY", "env_key")
	os.Setenv("PORT", "7000")
	defer os.Unsetenv("API_KEY")
	defer os.Unsetenv("PORT")
	var cfg Config
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}

	if cfg.APIKey != "env_key" {
		t.Errorf("expected APIKey 'env_key', got '%s'", cfg.APIKey)
	}
	if cfg.Port != 7000 {
		t.Errorf("expected Port 7000, got %d", cfg.Port)
	}
}

func TestLoad_NotAPointerToStruct(t *testing.T) {
	type Config struct {
		APIKey string `ms:"API_KEY"`
	}
	var cfg Config
	err := env.Load(cfg) // Passing struct, not pointer
	if err != env.ErrNotAPointerToStruct {
		t.Errorf("expected ErrNotAPointerToStruct, got %v", err)
	}
}

func TestLoad_InvalidEnvValue(t *testing.T) {
	type Config struct {
		Port int `env:"PORT"`
	}
	//
	path := ".nonexistent.tkl"
	os.Remove(path)

	os.Setenv("PORT", "not_a_number")
	defer os.Unsetenv("PORT")
	var cfg Config
	err := env.LoadFromPath(path, &cfg)
	if err == nil {
		t.Error("expected error for invalid env value, got nil")
	}
}

func TestLoad_UnsupportedType(t *testing.T) {
	type Config struct {
		Map map[string]string `env:"MAP"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("MAP", "some_value")
	defer os.Unsetenv("MAP")
	var cfg Config
	err := env.LoadFromPath(path, &cfg)
	if err == nil {
		t.Error("expected error for unsupported type, got nil")
	}
}
