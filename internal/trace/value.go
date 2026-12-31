package trace

import (
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// HiddenValue is shown instead of a secret.
const HiddenValue = "(hidden)"

// Secret reports whether something with this name should not appear in a trace.
func Secret(name string) bool {
	name = strings.ToLower(name)
	for _, s := range [...]string{"password", "passwd", "passphrase", "secret", "token", "credential", "apikey", "api_key", "pincode", "cvc", "cvv"} {
		if strings.Contains(name, s) {
			return true
		}
	}
	return name == "pin" || name == "otp"
}

// limit is how long the text for a value can be.
const limit = 160

// Value returns a short text for a value. It looks only at as much of the value as fits, and leaves out
// what is in fields whose name is that of a secret.
func Value(name string, v any) string {
	if Secret(name) {
		return HiddenValue
	}
	w := writer{left: limit}
	w.value(reflect.ValueOf(v), 0)
	return w.String()
}

type writer struct {
	strings.Builder
	left int
}

func (w *writer) text(s string) {
	if w.left <= 0 {
		return
	}
	if len(s) > w.left {
		s = s[:w.left]
		for !utf8.ValidString(s) && len(s) > 0 {
			s = s[:len(s)-1]
		}
		s, w.left = s+"…", 0
	}
	w.left -= len(s)
	w.WriteString(s)
}

var (
	stringer = reflect.TypeFor[fmt.Stringer]()
	problem  = reflect.TypeFor[error]()
)

func (w *writer) value(v reflect.Value, depth int) {
	if w.left <= 0 {
		return
	}
	if !v.IsValid() {
		w.text("nil")
		return
	}
	t := v.Type()
	if v.CanInterface() && depth < 4 {
		if t == reflect.TypeFor[time.Time]() {
			w.text(v.Interface().(time.Time).Format("2006-01-02 15:04:05"))
			return
		}
		if t.Implements(problem) || t.Implements(stringer) {
			if (v.Kind() != reflect.Pointer && v.Kind() != reflect.Interface) || !v.IsNil() {
				w.text(described(v.Interface()))
				return
			}
		}
	}
	switch v.Kind() {
	case reflect.String:
		s := v.String()
		if len(s) > limit {
			s = s[:limit]
		}
		w.text(strconv.Quote(s))
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64, reflect.Uint, reflect.Uint8, reflect.Uint16,
		reflect.Uint32, reflect.Uint64, reflect.Uintptr, reflect.Float32, reflect.Float64, reflect.Complex64, reflect.Complex128:
		w.text(fmt.Sprint(v))
	case reflect.Pointer:
		if v.IsNil() {
			w.text("nil")
		} else if depth > 2 {
			w.text("&…")
		} else {
			w.text("&")
			w.value(v.Elem(), depth+1)
		}
	case reflect.Interface:
		w.value(v.Elem(), depth)
	case reflect.Slice, reflect.Array:
		if v.Kind() == reflect.Slice && v.IsNil() {
			w.text("[]")
			return
		}
		if n := v.Len(); n > 4 {
			w.text(strconv.Itoa(n) + " × ")
		}
		w.text("[")
		for i := 0; i < v.Len() && w.left > 0; i++ {
			if i > 0 {
				w.text(" ")
			}
			w.value(v.Index(i), depth+1)
		}
		w.text("]")
	case reflect.Map:
		w.text("map[")
		it := v.MapRange()
		for i := 0; it.Next() && w.left > 0; i++ {
			if i > 0 {
				w.text(" ")
			}
			w.value(it.Key(), depth+1)
			w.text(":")
			if it.Key().Kind() == reflect.String && Secret(it.Key().String()) {
				w.text(HiddenValue)
			} else {
				w.value(it.Value(), depth+1)
			}
		}
		w.text("]")
	case reflect.Struct:
		w.text("{")
		for i := 0; i < v.NumField() && w.left > 0; i++ {
			if i > 0 {
				w.text(" ")
			}
			f := t.Field(i)
			w.text(f.Name + ":")
			if Secret(f.Name) {
				w.text(HiddenValue)
			} else {
				w.value(v.Field(i), depth+1)
			}
		}
		w.text("}")
	default: // functions and channels
		if v.IsNil() {
			w.text("nil")
		} else {
			w.text(t.String())
		}
	}
}

// described calls Error or String of a value, which may panic.
func described(v any) (s string) {
	defer func() {
		if recover() != nil {
			s = fmt.Sprintf("%T", v)
		}
	}()
	if err, ok := v.(error); ok {
		return "error " + strconv.Quote(err.Error())
	}
	return v.(fmt.Stringer).String()
}
