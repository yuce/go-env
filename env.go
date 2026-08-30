package env

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"strconv"

	"github.com/yuce/mapstructure"
)

const (
	DefaultEnvFile = ".env.tkl"
	tagEnv         = "env"
)

var (
	ErrNotAPointerToStruct = errors.New("destination must be a pointer to a struct")
)

// Load loads configuration from the default .env.tkl file in the current working directory.
// If the file does not exist, it loads from environment variables.
func Load(dst any, opts ...Option) error {
	var o Options
	o.applyDefaults()
	for _, opt := range opts {
		if err := opt(&o); err != nil {
			return fmt.Errorf("env: configuration: %w", err)
		}
	}
	if o.EnvFile != "" {
		o.ValueProviders = append(o.ValueProviders, func() (KeyValues, error) {
			return loadEnvFromPath(DefaultEnvFile)
		})
	}
	return loadValues(dst, o)
}

// LoadFromPath loads configuration from the file at path.
// If the file does not exist, it loads from environment variables.
// Deprecated
func LoadFromPath(path string, dst any) error {
	if path == "" {
		return fmt.Errorf("env: path is required with LoadFromPath")
	}
	var o Options
	o.applyDefaults()
	o.EnvFile = path
	o.ValueProviders = append(o.ValueProviders, func() (KeyValues, error) {
		return loadEnvFromPath(o.EnvFile)
	})
	return loadValues(dst, o)
}

func loadValues(dst any, opts Options) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return ErrNotAPointerToStruct
	}
	ok, err := loadFromValueProviders(opts.ValueProviders, dst)
	if err != nil {
		return err
	}
	if ok {
		return nil
	}
	return loadFromEnv(dst)
}

func loadFromValueProviders(vps []ValueProvider, dst any) (ok bool, err error) {
	kvs := map[string]any{}
	for _, vp := range vps {
		m, err := vp()
		if err != nil {
			return false, fmt.Errorf("env: loading values: %w", err)
		}
		if m != nil {
			maps.Copy(kvs, m)
			ok = true
		}
	}
	if ok {
		dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			Result:               dst,
			TagName:              tagEnv,
			IgnoreUntaggedFields: true,
		})
		if err != nil {
			return false, fmt.Errorf("env: decoding: %w", err)
		}
		if err := dec.Decode(kvs); err != nil {
			return false, fmt.Errorf("env: failed to decode map to struct: %w", err)
		}
	}
	return ok, nil
}

func loadFromEnv(dst any) error {
	v := reflect.ValueOf(dst)
	v = v.Elem()
	t := v.Type()
	for i := 0; i < v.NumField(); i++ {
		field := v.Field(i)
		fieldType := t.Field(i)
		if !field.CanSet() {
			continue
		}
		tag := fieldType.Tag.Get(tagEnv)
		if tag == "" {
			continue
		}
		val := os.Getenv(tag)
		if val == "" {
			continue
		}
		if err := setField(field, val); err != nil {
			return fmt.Errorf("failed to set field '%s' from env '%s': %w", fieldType.Name, tag, err)
		}
	}
	return nil
}

func setField(field reflect.Value, val string) error {
	switch field.Kind() {
	case reflect.String:
		field.SetString(val)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(val, 10, 64)
		if err != nil {
			return err
		}
		field.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := strconv.ParseUint(val, 10, 64)
		if err != nil {
			return err
		}
		field.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return err
		}
		field.SetFloat(f)
	case reflect.Bool:
		b, err := strconv.ParseBool(val)
		if err != nil {
			return err
		}
		field.SetBool(b)
	default:
		return fmt.Errorf("unsupported type: %s", field.Kind())
	}
	return nil
}
