package env

import (
	"errors"
	"fmt"
	"maps"
	"os"
	"reflect"
	"strconv"
	"strings"

	"github.com/yuce/mapstructure"
)

const (
	DefaultEnvFile = ".env.tkl"
	tagEnv         = "env"
)

var (
	ErrNotAPointerToStructOrMap = errors.New("destination must be a pointer to a struct or a string-to-any map")
	ErrInvalidMap               = errors.New("destination is not a string-to-any map")
)

// Load loads configuration from the default .env.tkl file in the current working directory.
// If the file does not exist, it loads from environment variables.
func Load(dst any, opts ...Option) error {
	var o Options
	if err := o.apply(opts); err != nil {
		return err
	}
	return loadValues(dst, o)
}

// LoadFromPath loads configuration from the file at path.
// If the file does not exist, it loads from environment variables.
// Deprecated
func LoadFromPath(path string, dst any) error {
	return Load(dst, WithEnvPath(path), UseEnviron(true))
}

func loadValues(dst any, opts Options) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Map && (v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct) {
		return ErrNotAPointerToStructOrMap
	}
	opts.ValueProviders = append(opts.ValueProviders, func() (KeyValues, error) {
		return loadEnvFromPath(opts.EnvFile)
	})
	var kvs map[string]any
	var ok bool
	if v.Kind() == reflect.Map {
		kvs, ok = dst.(map[string]any)
		if !ok {
			return ErrInvalidMap
		}
	} else {
		kvs = map[string]any{}
	}
	ok, err := loadFromValueProviders(opts.ValueProviders, kvs)
	if err != nil {
		return err
	}
	if ok && v.Kind() == reflect.Map {
		return nil
	}
	if ok {
		dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			Result:               dst,
			TagName:              tagEnv,
			IgnoreUntaggedFields: true,
		})
		if err != nil {
			return fmt.Errorf("env: decoding: %w", err)
		}
		if err := dec.Decode(kvs); err != nil {
			return fmt.Errorf("env: failed to decode map to struct: %w", err)
		}
		return nil
	}
	if !opts.UseEnviron {
		return nil
	}
	if v.Kind() == reflect.Map {
		loadFromEnvMap(kvs)
		return nil
	}
	return loadFromEnvStruct(dst)
}

func loadFromValueProviders(vps []ValueProvider, kvs map[string]any) (ok bool, err error) {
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
	return ok, nil
}

func loadFromEnvMap(dst map[string]any) {
	for _, kv := range os.Environ() {
		k, v, _ := strings.Cut(kv, "=")
		dst[k] = v
	}
}

func loadFromEnvStruct(dst any) error {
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
		i, err := parseTickleInt(val)
		if err != nil {
			return err
		}
		field.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := parseTickleUint(val)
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
	case reflect.Slice:
		parts := strings.Split(val, ",")
		slice := reflect.MakeSlice(field.Type(), len(parts), len(parts))
		for i := range parts {
			part := strings.TrimSpace(parts[i])
			if err := setSliceElement(slice.Index(i), part); err != nil {
				return fmt.Errorf("element %d: %w", i, err)
			}
		}
		field.Set(slice)
	default:
		return fmt.Errorf("unsupported type: %s", field.Kind())
	}
	return nil
}

func setSliceElement(elem reflect.Value, val string) error {
	switch elem.Kind() {
	case reflect.String:
		elem.SetString(val)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := parseTickleInt(val)
		if err != nil {
			return err
		}
		elem.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		u, err := parseTickleUint(val)
		if err != nil {
			return err
		}
		elem.SetUint(u)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(val, 64)
		if err != nil {
			return err
		}
		elem.SetFloat(f)
	case reflect.Bool:
		b, err := strconv.ParseBool(val)
		if err != nil {
			return err
		}
		elem.SetBool(b)
	default:
		return fmt.Errorf("unsupported slice element type: %s", elem.Kind())
	}
	return nil
}

func parseTickleInt(val string) (int64, error) {
	switch {
	case strings.HasPrefix(val, "0x") || strings.HasPrefix(val, "0X"):
		u, err := strconv.ParseUint(val[2:], 16, 64)
		if err != nil {
			return 0, err
		}
		return int64(u), nil
	case strings.HasPrefix(val, "0o") || strings.HasPrefix(val, "0O"):
		u, err := strconv.ParseUint(val[2:], 8, 64)
		if err != nil {
			return 0, err
		}
		return int64(u), nil
	case strings.HasPrefix(val, "0d") || strings.HasPrefix(val, "0D"):
		u, err := strconv.ParseUint(val[2:], 10, 64)
		if err != nil {
			return 0, err
		}
		return int64(u), nil
	default:
		return strconv.ParseInt(val, 10, 64)
	}
}

func parseTickleUint(val string) (uint64, error) {
	switch {
	case strings.HasPrefix(val, "0x") || strings.HasPrefix(val, "0X"):
		return strconv.ParseUint(val[2:], 16, 64)
	case strings.HasPrefix(val, "0o") || strings.HasPrefix(val, "0O"):
		return strconv.ParseUint(val[2:], 8, 64)
	case strings.HasPrefix(val, "0d") || strings.HasPrefix(val, "0D"):
		return strconv.ParseUint(val[2:], 10, 64)
	default:
		return strconv.ParseUint(val, 10, 64)
	}
}
