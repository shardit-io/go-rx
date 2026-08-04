package rxflag

import (
	"os"
	"strconv"
	"strings"
)

// ParseFlag parses a command-line flag named `name` into a value of type T.
// It supports the following flag forms:
//
//	--name=value      (value after `=`)
//	--name value      (value as the next argument, except for boolean flags)
//	--name            (boolean flag, interpreted as true)
//
// Supported types for T:
//   - string
//   - bool
//   - signed ints: int, int8, int16, int32, int64
//   - unsigned ints: uint, uint8, uint16, uint32, uint64, uintptr
//   - aliases: byte (uint8), rune (int32)
//   - floats: float32, float64
//   - (optional) complex numbers: complex64, complex128
//
// Returns the parsed value (or the provided default on parse error)
// and a boolean indicating whether the flag was present.
func Parse[T any](name string, defaultValue T) (T, bool) {
	name = "--" + name
	var zero T
	var raw string
	found := false

	for i := 0; i < len(os.Args); i++ {
		arg := os.Args[i]
		if strings.HasPrefix(arg, name+"=") {
			raw = strings.SplitN(arg, "=", 2)[1]
			found = true
			break
		}
		if arg == name {
			if _, ok := any(defaultValue).(bool); ok {
				raw = "true"
				found = true
				break
			}
			if i+1 < len(os.Args) && !strings.HasPrefix(os.Args[i+1], "-") {
				raw = os.Args[i+1]
				found = true
				break
			}
		}
	}

	if !found {
		return defaultValue, false
	}

	switch any(defaultValue).(type) {
	case string:
		return any(raw).(T), true

	case bool:
		v, err := strconv.ParseBool(raw)
		if err != nil {
			return zero, false
		}
		return any(v).(T), true

	// Signed ints
	case int:
		v, err := strconv.Atoi(raw)
		if err != nil {
			return zero, false
		}
		return any(v).(T), true
	case int8:
		v, err := strconv.ParseInt(raw, 10, 8)
		if err != nil {
			return zero, false
		}
		return any(int8(v)).(T), true
	case int16:
		v, err := strconv.ParseInt(raw, 10, 16)
		if err != nil {
			return zero, false
		}
		return any(int16(v)).(T), true
	case int32:
		v, err := strconv.ParseInt(raw, 10, 32)
		if err != nil {
			return zero, false
		}
		return any(int32(v)).(T), true
	case int64:
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil {
			return zero, false
		}
		return any(v).(T), true

	// Unsigned ints
	case uint:
		v, err := strconv.ParseUint(raw, 10, 0)
		if err != nil {
			return zero, false
		}
		return any(uint(v)).(T), true
	case uint8:
		v, err := strconv.ParseUint(raw, 10, 8)
		if err != nil {
			return zero, false
		}
		return any(uint8(v)).(T), true
	case uint16:
		v, err := strconv.ParseUint(raw, 10, 16)
		if err != nil {
			return zero, false
		}
		return any(uint16(v)).(T), true
	case uint32:
		v, err := strconv.ParseUint(raw, 10, 32)
		if err != nil {
			return zero, false
		}
		return any(uint32(v)).(T), true
	case uint64:
		v, err := strconv.ParseUint(raw, 10, 64)
		if err != nil {
			return zero, false
		}
		return any(v).(T), true
	case uintptr:
		v, err := strconv.ParseUint(raw, 10, 0)
		if err != nil {
			return zero, false
		}
		return any(uintptr(v)).(T), true

	// Floats
	case float32:
		f, err := strconv.ParseFloat(raw, 32)
		if err != nil {
			return zero, false
		}
		return any(float32(f)).(T), true
	case float64:
		f, err := strconv.ParseFloat(raw, 64)
		if err != nil {
			return zero, false
		}
		return any(f).(T), true

	// Complex (опционально)
	case complex64:
		c, err := strconv.ParseComplex(raw, 64)
		if err != nil {
			return zero, false
		}
		return any(complex64(c)).(T), true
	case complex128:
		c, err := strconv.ParseComplex(raw, 128)
		if err != nil {
			return zero, false
		}
		return any(c).(T), true

	default:
		// Тип не поддержан
		return zero, false
	}
}
