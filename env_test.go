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

func TestLoad_SliceFromFile(t *testing.T) {
	type SliceConfig struct {
		Addr      string   `env:"ADDRESS"`
		Usernames []string `env:"USER_NAMES"`
		Ports     []int    `env:"PORTS"`
	}
	path := filepath.Join(t.TempDir(), ".test.env.tkl")
	createLocalConfig(t, path, `ADDRESS: | http://myapp.com
USER_NAMES: [
    | admin1
    | admin2
]
PORTS: [5000, 6000]`)
	var cfg SliceConfig
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if cfg.Addr != "http://myapp.com" {
		t.Errorf("expected Addr 'http://myapp.com', got '%s'", cfg.Addr)
	}
	if len(cfg.Usernames) != 2 {
		t.Errorf("expected 2 usernames, got %d", len(cfg.Usernames))
	} else {
		if cfg.Usernames[0] != "admin1" {
			t.Errorf("expected Usernames[0] 'admin1', got '%s'", cfg.Usernames[0])
		}
		if cfg.Usernames[1] != "admin2" {
			t.Errorf("expected Usernames[1] 'admin2', got '%s'", cfg.Usernames[1])
		}
	}
	if len(cfg.Ports) != 2 {
		t.Errorf("expected 2 ports, got %d", len(cfg.Ports))
	} else {
		if cfg.Ports[0] != 5000 {
			t.Errorf("expected Ports[0] 5000, got %d", cfg.Ports[0])
		}
		if cfg.Ports[1] != 6000 {
			t.Errorf("expected Ports[1] 6000, got %d", cfg.Ports[1])
		}
	}
}

func TestLoad_SliceFromEnv(t *testing.T) {
	type SliceConfig struct {
		Addr      string    `env:"ADDRESS"`
		Usernames []string  `env:"USER_NAMES"`
		Ports     []int     `env:"PORTS"`
		Rates     []float64 `env:"RATES"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("ADDRESS", "http://myapp.com")
	os.Setenv("USER_NAMES", "admin1,admin2")
	os.Setenv("PORTS", "5000,6000")
	os.Setenv("RATES", "1.5,2.5")
	defer os.Unsetenv("ADDRESS")
	defer os.Unsetenv("USER_NAMES")
	defer os.Unsetenv("PORTS")
	defer os.Unsetenv("RATES")
	var cfg SliceConfig
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if cfg.Addr != "http://myapp.com" {
		t.Errorf("expected Addr 'http://myapp.com', got '%s'", cfg.Addr)
	}
	if len(cfg.Usernames) != 2 {
		t.Errorf("expected 2 usernames, got %d", len(cfg.Usernames))
	} else {
		if cfg.Usernames[0] != "admin1" {
			t.Errorf("expected Usernames[0] 'admin1', got '%s'", cfg.Usernames[0])
		}
		if cfg.Usernames[1] != "admin2" {
			t.Errorf("expected Usernames[1] 'admin2', got '%s'", cfg.Usernames[1])
		}
	}
	if len(cfg.Ports) != 2 {
		t.Errorf("expected 2 ports, got %d", len(cfg.Ports))
	} else {
		if cfg.Ports[0] != 5000 {
			t.Errorf("expected Ports[0] 5000, got %d", cfg.Ports[0])
		}
		if cfg.Ports[1] != 6000 {
			t.Errorf("expected Ports[1] 6000, got %d", cfg.Ports[1])
		}
	}
	if len(cfg.Rates) != 2 {
		t.Errorf("expected 2 rates, got %d", len(cfg.Rates))
	} else {
		if cfg.Rates[0] != 1.5 {
			t.Errorf("expected Rates[0] 1.5, got %f", cfg.Rates[0])
		}
		if cfg.Rates[1] != 2.5 {
			t.Errorf("expected Rates[1] 2.5, got %f", cfg.Rates[1])
		}
	}
}

func TestLoad_SliceSingleElement(t *testing.T) {
	type SliceConfig struct {
		Names []string `env:"NAMES"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("NAMES", "solo")
	defer os.Unsetenv("NAMES")
	var cfg SliceConfig
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if len(cfg.Names) != 1 {
		t.Errorf("expected 1 name, got %d", len(cfg.Names))
	} else if cfg.Names[0] != "solo" {
		t.Errorf("expected Names[0] 'solo', got '%s'", cfg.Names[0])
	}
}

func TestLoad_SliceInvalidElement(t *testing.T) {
	type SliceConfig struct {
		Ports []int `env:"PORTS"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("PORTS", "5000,not_a_number")
	defer os.Unsetenv("PORTS")
	var cfg SliceConfig
	err := env.LoadFromPath(path, &cfg)
	if err == nil {
		t.Error("expected error for invalid slice element, got nil")
	}
}

func TestLoad_SliceUintAndBool(t *testing.T) {
	type SliceConfig struct {
		UintPorts []uint `env:"UINT_PORTS"`
		Flags     []bool `env:"FLAGS"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("UINT_PORTS", "80,443")
	os.Setenv("FLAGS", "true,false")
	defer os.Unsetenv("UINT_PORTS")
	defer os.Unsetenv("FLAGS")
	var cfg SliceConfig
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if len(cfg.UintPorts) != 2 {
		t.Errorf("expected 2 uint ports, got %d", len(cfg.UintPorts))
	} else {
		if cfg.UintPorts[0] != 80 {
			t.Errorf("expected UintPorts[0] 80, got %d", cfg.UintPorts[0])
		}
		if cfg.UintPorts[1] != 443 {
			t.Errorf("expected UintPorts[1] 443, got %d", cfg.UintPorts[1])
		}
	}
	if len(cfg.Flags) != 2 {
		t.Errorf("expected 2 flags, got %d", len(cfg.Flags))
	} else {
		if cfg.Flags[0] != true {
			t.Errorf("expected Flags[0] true, got %v", cfg.Flags[0])
		}
		if cfg.Flags[1] != false {
			t.Errorf("expected Flags[1] false, got %v", cfg.Flags[1])
		}
	}
}

func TestLoad_TickNumberPrefixes_Int(t *testing.T) {
	type PrefixConfig struct {
		Hex     int `env:"HEX_VAL"`
		Octal   int `env:"OCTAL_VAL"`
		Decimal int `env:"DECIMAL_VAL"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("HEX_VAL", "0xff")
	os.Setenv("OCTAL_VAL", "0o17")
	os.Setenv("DECIMAL_VAL", "0d42")
	defer os.Unsetenv("HEX_VAL")
	defer os.Unsetenv("OCTAL_VAL")
	defer os.Unsetenv("DECIMAL_VAL")
	var cfg PrefixConfig
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if cfg.Hex != 255 {
		t.Errorf("expected Hex 255, got %d", cfg.Hex)
	}
	if cfg.Octal != 15 {
		t.Errorf("expected Octal 15, got %d", cfg.Octal)
	}
	if cfg.Decimal != 42 {
		t.Errorf("expected Decimal 42, got %d", cfg.Decimal)
	}
}

func TestLoad_TickNumberPrefixes_Uint(t *testing.T) {
	type PrefixConfig struct {
		Hex     uint `env:"HEX_VAL"`
		Octal   uint `env:"OCTAL_VAL"`
		Decimal uint `env:"DECIMAL_VAL"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("HEX_VAL", "0xff")
	os.Setenv("OCTAL_VAL", "0o17")
	os.Setenv("DECIMAL_VAL", "0d42")
	defer os.Unsetenv("HEX_VAL")
	defer os.Unsetenv("OCTAL_VAL")
	defer os.Unsetenv("DECIMAL_VAL")
	var cfg PrefixConfig
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if cfg.Hex != 255 {
		t.Errorf("expected Hex 255, got %d", cfg.Hex)
	}
	if cfg.Octal != 15 {
		t.Errorf("expected Octal 15, got %d", cfg.Octal)
	}
	if cfg.Decimal != 42 {
		t.Errorf("expected Decimal 42, got %d", cfg.Decimal)
	}
}

func TestLoad_TickNumberPrefixes_Slice(t *testing.T) {
	type SliceConfig struct {
		HexPorts   []int  `env:"HEX_PORTS"`
		OctalUints []uint `env:"OCTAL_UINTS"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("HEX_PORTS", "0x1f4,0x2")
	os.Setenv("OCTAL_UINTS", "0o10,0o25")
	defer os.Unsetenv("HEX_PORTS")
	defer os.Unsetenv("OCTAL_UINTS")
	var cfg SliceConfig
	err := env.LoadFromPath(path, &cfg)
	if err != nil {
		t.Errorf("LoadFromPath failed: %v", err)
	}
	if len(cfg.HexPorts) != 2 {
		t.Errorf("expected 2 hex ports, got %d", len(cfg.HexPorts))
	} else {
		if cfg.HexPorts[0] != 500 {
			t.Errorf("expected HexPorts[0] 500, got %d", cfg.HexPorts[0])
		}
		if cfg.HexPorts[1] != 2 {
			t.Errorf("expected HexPorts[1] 2, got %d", cfg.HexPorts[1])
		}
	}
	if len(cfg.OctalUints) != 2 {
		t.Errorf("expected 2 octal uints, got %d", len(cfg.OctalUints))
	} else {
		if cfg.OctalUints[0] != 8 {
			t.Errorf("expected OctalUints[0] 8, got %d", cfg.OctalUints[0])
		}
		if cfg.OctalUints[1] != 21 {
			t.Errorf("expected OctalUints[1] 21, got %d", cfg.OctalUints[1])
		}
	}
}

func TestLoad_TickNumberPrefixes_Invalid(t *testing.T) {
	type PrefixConfig struct {
		Hex int `env:"HEX_VAL"`
	}
	path := ".nonexistent.tkl"
	os.Remove(path)
	os.Setenv("HEX_VAL", "0xZZ")
	defer os.Unsetenv("HEX_VAL")
	var cfg PrefixConfig
	err := env.LoadFromPath(path, &cfg)
	if err == nil {
		t.Error("expected error for invalid hex value, got nil")
	}
}
