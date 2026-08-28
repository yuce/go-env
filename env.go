package env

import (
	"errors"
	"fmt"
	"os"
	"reflect"
	"strconv"

	"github.com/yuce/mapstructure"

	"codeberg.org/yuce/go-env/internal"
)

const (
	DefaultFilePath = ".env.tkl"
	tagEnv          = "env"
)

var (
	ErrNotAPointerToStruct = errors.New("destination must be a pointer to a struct")
)

// Load loads configuration from the default .env.tkl file in the current working directory.
// If the file does not exist, it loads from environment variables.
func Load(dst any) error {
	return LoadFromPath(DefaultFilePath, dst)
}

// LoadFromPath loads configuration from the file at path.
// If the file does not exist, it loads from environment variables.
func LoadFromPath(path string, dst any) error {
	_, err := os.Stat(path)
	if err == nil {
		// File exists, load from file
		m, err := internal.LoadFromPath(path)
		if err != nil {
			return err
		}
		dec, err := mapstructure.NewDecoder(&mapstructure.DecoderConfig{
			Result:               dst,
			TagName:              tagEnv,
			IgnoreUntaggedFields: true,
		})
		if err != nil {
			return fmt.Errorf("decoding: %w", err)
		}
		if err := dec.Decode(m); err != nil {
			return fmt.Errorf("failed to decode map to struct: %w", err)
		}
		return nil
	}
	if os.IsNotExist(err) {
		// File does not exist, load from environment
		return loadFromEnv(dst)
	}
	// Some other error (e.g. permission denied)
	return fmt.Errorf("failed to check file existence: %w", err)
}

func loadFromEnv(dst any) error {
	v := reflect.ValueOf(dst)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return ErrNotAPointerToStruct
	}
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
			return fmt.Errorf("failed to set field %s from env %s: %w", fieldType.Name, tag, err)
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
