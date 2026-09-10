package env_test

import (
	"os"
	"path/filepath"
	"testing"

	"codeberg.org/yuce/go-env"
)

type Config struct {
	APIKey string `env:"API_KEY"`
	Port   int    `env:"PORT"`
}

func TestLoad_FileExists(t *testing.T) {
	path := filepath.Join(t.TempDir(), ".test.env.tkl")
	createLocalConfig(t, path, "API_KEY: | file_key\nPORT: 8080")
	// Set env var to ensure it's ignored
	os.Setenv("API_KEY", "env_key")
	os.Setenv("PORT", "7000")
	defer os.Unsetenv("API_KEY")
	defer os.Unsetenv("PORT")
	var cfg Config
	err := env.LoadFromPath(path, &cfg)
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
	path := ".nonexistent.tkl"
	// Ensure file does not exist
	_ = os.Remove(path)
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
	if err != env.ErrNotAPointerToStructOrMap {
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

func TestValueProviders(t *testing.T) {
	localName := ".test.env.tkl"
	localDir := t.TempDir()
	localPath := filepath.Join(localDir, localName)
	createLocalConfig(t, localPath, "API_KEY: | from_local")
	homeDir := t.TempDir()
	globalPath := filepath.Join(homeDir, ".env.global.tkl")
	createLocalConfig(t, globalPath, "API_KEY: | from_global\nPORT: 8080")
	var cfg Config
	if err := os.Chdir(localDir); err != nil {
		t.Fatal(err)
	}
	err := env.Load(&cfg,
		env.WithHomeDir(homeDir),
		env.WithDefaultGlobalEnvFile(),
		env.WithEnvFile(localName),
	)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if cfg.APIKey != "from_local" {
		t.Errorf("expected APIKey 'from_local', got '%s'", cfg.APIKey)
	}
	if cfg.Port != 8080 {
		t.Errorf("expected Port 8080, got %d", cfg.Port)
	}
}

func TestMapDestWithConfigFile(t *testing.T) {
	localDir := t.TempDir()
	localPath := filepath.Join(localDir, env.DefaultEnvFile)
	createLocalConfig(t, localPath, "API_KEY: | from_local")
	if err := os.Chdir(localDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("API_KEY", "from_env"); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{}
	err := env.Load(cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	apiKey, _ := cfg["API_KEY"]
	target := "from_local"
	if apiKey != target {
		t.Errorf("expected APIKey '%s', got '%s'", target, apiKey)
	}
}

func TestMapDestWithEnv(t *testing.T) {
	localDir := t.TempDir()
	if err := os.Chdir(localDir); err != nil {
		t.Fatal(err)
	}
	if err := os.Setenv("API_KEY", "from_env"); err != nil {
		t.Fatal(err)
	}
	cfg := map[string]any{}
	err := env.Load(cfg, env.UseEnviron(true))
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	apiKey, _ := cfg["API_KEY"]
	target := "from_env"
	if apiKey != target {
		t.Errorf("expected APIKey %q, got %q", target, apiKey)
	}
}

func createLocalConfig(t *testing.T, path, content string) {
	// Create a temporary tickle file
	t.Logf("Temporary env file created at: %s", path)
	t.Cleanup(func() {
		_ = os.Remove(path)
	})
	err := os.WriteFile(path, []byte(content), 0644)
	if err != nil {
		t.Fatalf("failed to create test file: %v", err)
	}
}
