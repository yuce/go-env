package env

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"codeberg.org/yuce/go-env/internal"
)

const (
	DefaultGlobalEnvFile = ".env.global.tkl"
)

type KeyValues map[string]any

type Options struct {
	EnvFile        string
	ValueProviders []ValueProvider
	HomeDir        string
	UseEnviron     bool
}

func (op *Options) apply(opts []Option) error {
	op.EnvFile = DefaultEnvFile
	home, err := os.UserHomeDir()
	// checking for nil!
	if err == nil {
		op.HomeDir = home
	}
	for _, opt := range opts {
		if err := opt(op); err != nil {
			return fmt.Errorf("env: configuration: %w", err)
		}
	}
	return nil
}

type ValueProvider func() (KeyValues, error)

type Option func(opt *Options) error

func UseEnviron(enabled bool) Option {
	return func(opt *Options) error {
		opt.UseEnviron = enabled
		return nil
	}
}

func WithEnvFile(filename string) Option {
	return func(opt *Options) error {
		if strings.Contains(filename, "/") {
			return errors.New("filename must not contain a forward or backward slash with WithEnvFile option")
		}
		opt.EnvFile = filename
		return nil
	}
}

func WithValueProvider(provider ValueProvider) Option {
	return func(opt *Options) error {
		opt.ValueProviders = append(opt.ValueProviders, provider)
		return nil
	}
}

func WithDefaultGlobalEnvFile() Option {
	return func(opt *Options) error {
		vp := func() (KeyValues, error) {
			if opt.HomeDir == "" {
				// global env file is optional
				return nil, nil
			}
			path := filepath.Join(opt.HomeDir, DefaultGlobalEnvFile)
			return loadEnvFromPath(path)
		}
		opt.ValueProviders = append(opt.ValueProviders, vp)
		return nil
	}
}

// WithHomeDir sets the effective HOME dir.
// This is useful mostly for testing.
// If set, it must be the first option to be set.
func WithHomeDir(dir string) Option {
	return func(opt *Options) error {
		opt.HomeDir = dir
		return nil
	}
}

func WithEnvPath(fullPath string) Option {
	return func(opt *Options) error {
		if fullPath == "" {
			return errors.New("path is required with WithEnvPath option")
		}
		vp := func() (KeyValues, error) {
			return loadEnvFromPath(fullPath)
		}
		opt.ValueProviders = append(opt.ValueProviders, vp)
		return nil
	}
}

//func WithEnvFile(filename string) Option {
//	return func(opt *Options) error {
//		filename = filepath.ToSlash(filename)
//		if strings.Contains(filename, "/") {
//			return errors.New("filename must not contain a forward or backward slash with WithEnvFile option")
//		}
//		vp := func() (KeyValues, error) {
//			return loadEnvFromPath(DefaultEnvFile)
//		}
//		opt.ValueProviders = append(opt.ValueProviders, vp)
//		return nil
//	}
//}

func loadEnvFromPath(path string) (KeyValues, error) {
	kvs, err := internal.LoadFromPath(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			// global env file is optional
			return nil, nil
		}
		return nil, fmt.Errorf("loading env from '%s': %w", path, err)
	}
	return kvs, nil
}
