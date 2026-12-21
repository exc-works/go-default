package go_default

import (
	"encoding"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/url"
	"reflect"
	"strconv"
	"strings"
	"time"
)

const diveTagValue = "dive"

var (
	ErrNotPointer       = errors.New("input must be a pointer to a struct")
	textUnmarshalerType = reflect.TypeOf((*encoding.TextUnmarshaler)(nil)).Elem()
)

// DefaultSetter set the default value for a field
//
//   - path is the full path of the field, like "foo.bar.baz"
//   - fieldValue is the reflect.Value of the field
//   - value is the default text after optional provider resolution
type DefaultSetter func(path string, fieldValue reflect.Value, value string) (set bool, err error)

// DurationSetter set the default value for time.Duration
func DurationSetter(path string, fieldValue reflect.Value, value string) (set bool, err error) {
	if fieldValue.Type() != reflect.TypeOf(time.Duration(0)) {
		return false, nil
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		return false, fmt.Errorf("cannot set default value for %s, parse %s to %s failed", path, value, fieldValue.Type().String())
	}
	fieldValue.Set(reflect.ValueOf(d))
	return true, nil
}

// TimeSetter set the default value for time.Time
//
// The default layout is time.RFC3339, you can specify a custom layout by separating the value with a semicolon.
// For example, "Fri, 10 Jan 2025 17:20:00 UTC;Mon, 02 Jan 2006 15:04:05 MST"
func TimeSetter(path string, fieldValue reflect.Value, value string) (set bool, err error) {
	switch fieldValue.Type() {
	case reflect.TypeOf(time.Time{}):
		if !fieldValue.Interface().(time.Time).IsZero() {
			return true, nil
		}
	case reflect.TypeOf((*time.Time)(nil)):
		if !fieldValue.IsNil() {
			return true, nil
		}
	default:
		return false, nil
	}
	text, layout, custom := strings.Cut(value, ";")
	if !custom {
		layout = time.RFC3339
	}
	t, err := time.Parse(layout, text)
	if err != nil {
		return false, fmt.Errorf("cannot set default value for %s, parse %s to %s failed: %w", path, value, fieldValue.Type(), err)
	}
	if fieldValue.Kind() == reflect.Pointer {
		fieldValue.Set(reflect.ValueOf(&t))
	} else {
		fieldValue.Set(reflect.ValueOf(t))
	}
	return true, nil
}

// URLSetter set the default value for *url.URL
func URLSetter(path string, fieldValue reflect.Value, value string) (set bool, err error) {
	if fieldValue.Type() != reflect.TypeOf(&url.URL{}) {
		return false, nil
	}
	if !fieldValue.IsNil() {
		return true, nil // already set
	}
	u, err := url.Parse(value)
	if err != nil {
		return false, fmt.Errorf("cannot set default value for %s, parse %s to %s failed", path, value, fieldValue.Type().String())
	}
	fieldValue.Set(reflect.ValueOf(u))
	return true, nil
}

// IPAddrSetter set the default value for *net.IPAddr
func IPAddrSetter(path string, fieldValue reflect.Value, value string) (set bool, err error) {
	if fieldValue.Type() != reflect.TypeOf(&net.IPAddr{}) {
		return false, nil
	}
	if !fieldValue.IsNil() {
		return true, nil // already set
	}
	ipAddr, err := net.ResolveIPAddr("", value)
	if err != nil {
		return false, fmt.Errorf("cannot set default value for %s, parse %s to %s failed", path, value, fieldValue.Type().String())
	}
	fieldValue.Set(reflect.ValueOf(ipAddr))
	return true, nil
}

// ByteSliceSetter set the default value for []byte
//
// The value can be a hex string or base64 string, like "0x1234" or "SGVsbG8="
func ByteSliceSetter(path string, fieldValue reflect.Value, value string) (set bool, err error) {
	if fieldValue.Type() != reflect.TypeOf([]byte{}) {
		return false, nil
	}
	if fieldValue.Len() > 0 {
		return true, nil // already set
	}
	if value == "" {
		return true, nil
	}
	if strings.HasPrefix(value, "0x") {
		b, err := hex.DecodeString(value[2:])
		if err != nil {
			return false, fmt.Errorf("cannot set default value for %s, decode %s to %s failed", path, value, fieldValue.Type().String())
		}
		fieldValue.Set(reflect.ValueOf(b))
	} else {
		b, err := base64.StdEncoding.DecodeString(value)
		if err != nil {
			return false, fmt.Errorf("cannot set default value for %s, decode %s to %s failed", path, value, fieldValue.Type().String())
		}
		fieldValue.Set(reflect.ValueOf(b))
	}
	return true, nil
}

// TextUnmarshalerSetter parses a default using the field type's text decoder.
func TextUnmarshalerSetter(path string, fieldValue reflect.Value, value string) (bool, error) {
	t := fieldValue.Type()
	isPointer := t.Kind() == reflect.Pointer
	if isPointer {
		t = t.Elem()
	}
	// A value struct tagged for traversal may inherit a decoder from an embedded field.
	if !isPointer && t.Kind() == reflect.Struct && value == diveTagValue {
		return false, nil
	}
	if !reflect.PointerTo(t).Implements(textUnmarshalerType) {
		return false, nil
	}
	if !fieldValue.IsZero() {
		return true, nil
	}
	parsed := reflect.New(t)
	if err := parsed.Interface().(encoding.TextUnmarshaler).UnmarshalText([]byte(value)); err != nil {
		return false, fmt.Errorf("cannot set default value for %s, unmarshal %s failed: %w", path, value, err)
	}
	if isPointer {
		fieldValue.Set(parsed)
	} else {
		fieldValue.Set(parsed.Elem())
	}
	return true, nil
}

type Config struct {
	NilOnlyScalarPointers bool
	TagName               string          // default tag name
	Setters               []DefaultSetter // default setters to convert string to specific type
	Providers             map[string]DefaultProvider
	ProviderParser        ProviderParser
}

type Option func(cfg *Config)

// WithTagName set the tag name to search for default value
func WithTagName(tagName string) Option {
	return func(cfg *Config) {
		cfg.TagName = tagName
	}
}

// WithSetters set the default setters to convert string to specific type
func WithSetters(setters ...DefaultSetter) Option {
	return func(cfg *Config) {
		cfg.Setters = setters
	}
}

// WithNilOnlyScalarPointers preserves existing pointers to scalar values, including zero values.
func WithNilOnlyScalarPointers() Option {
	return func(cfg *Config) {
		cfg.NilOnlyScalarPointers = true
	}
}

func DefaultSetters() []DefaultSetter {
	return []DefaultSetter{
		DurationSetter,
		TimeSetter,
		URLSetter,
		IPAddrSetter,
		ByteSliceSetter,
		TextUnmarshalerSetter,
	}
}

// Struct set the default value for a struct
func Struct(input any, opts ...Option) error {
	cfg := &Config{
		TagName:        "default",
		Setters:        DefaultSetters(),
		ProviderParser: delimitedProvider("${", "}"),
	}

	for _, opt := range opts {
		opt(cfg)
	}

	v := reflect.ValueOf(input)
	if v.Kind() != reflect.Pointer || v.Elem().Kind() != reflect.Struct {
		return ErrNotPointer
	}

	walk := structWalk{
		cfg:         cfg,
		activeNodes: make(map[structNode]bool),
		activeTypes: make(map[reflect.Type]int),
	}
	return walk.fillStruct("", v, "")
}

// An embedded struct may share its address with its parent.
type structNode struct {
	typ  reflect.Type
	addr uintptr
}

// Each call to Struct tracks only the ancestors of the field being filled.
type structWalk struct {
	cfg         *Config
	activeNodes map[structNode]bool
	activeTypes map[reflect.Type]int
}

func (w *structWalk) fillStruct(deepName string, value reflect.Value, tagValue string) error {
	if value.Type().Elem().Kind() == reflect.Struct {
		t := value.Type().Elem()
		node := structNode{typ: t, addr: value.Pointer()}
		if w.activeNodes[node] {
			return nil
		}
		w.activeNodes[node] = true
		w.activeTypes[t]++
		defer func() {
			delete(w.activeNodes, node)
			w.activeTypes[t]--
		}()

		for i := 0; i < t.NumField(); i++ {
			field := t.Field(i)
			tagValue, present := field.Tag.Lookup(w.cfg.TagName)
			if !present {
				continue
			}
			fieldValue := value.Elem().Field(i)

			path := path(deepName, field.Name)
			if !w.shouldFill(fieldValue, tagValue) {
				continue
			}
			if !fieldValue.CanSet() {
				// An unexported embedded struct can still have writable promoted fields.
				embedded := reflect.Indirect(fieldValue)
				if field.Anonymous && embedded.Kind() == reflect.Struct {
					if err := w.fillStruct(path, embedded.Addr(), tagValue); err != nil {
						return err
					}
					continue
				}
				return fmt.Errorf("cannot set default value for %s, field is not settable", path)
			}

			if err := w.fillSome(path, fieldValue, tagValue); err != nil {
				return err
			}
		}
	} else {
		// not a pointer to a struct, fill the value by setters or set directly
		// e.g. *int, *string
		value = value.Elem()
		if !w.shouldFill(value, tagValue) {
			return nil
		}
		set, err := applySetters(deepName, value, tagValue, w.cfg.Setters)
		if err != nil {
			return err
		}
		if set {
			return nil
		}
		return w.setValue(deepName, value, tagValue)
	}
	return nil
}

func (w *structWalk) fillSome(path string, fieldValue reflect.Value, tagValue string) error {
	if name, ok := w.cfg.providerName(tagValue); ok {
		if !needsProvider(fieldValue) {
			return nil
		}
		provider := w.cfg.Providers[name]
		if provider == nil {
			return fmt.Errorf("cannot set default value for %s: unknown provider %q", path, name)
		}
		resolved, err := provider()
		if err != nil {
			return fmt.Errorf("cannot set default value for %s: provider %q: %w", path, name, err)
		}
		tagValue = resolved
	}

	set, err := applySetters(path, fieldValue, tagValue, w.cfg.Setters)
	if err != nil {
		return err
	}
	if set {
		return nil
	}

	switch fieldValue.Kind() {
	case reflect.Pointer:
		if fieldValue.IsNil() {
			elem := fieldValue.Type().Elem()
			if w.activeTypes[elem] > 0 {
				return nil
			}
			parsed := reflect.New(elem)
			if err := w.fillStruct(path, parsed, tagValue); err != nil {
				return err
			}
			fieldValue.Set(parsed)
			return nil
		}
		return w.fillStruct(path, fieldValue, tagValue)
	case reflect.Struct:
		return w.fillStruct(path, fieldValue.Addr(), tagValue)
	default:
		return w.setValue(path, fieldValue, tagValue)
	}
}

func isScalar(kind reflect.Kind) bool {
	switch kind {
	case reflect.String, reflect.Bool,
		reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64:
		return true
	}
	return false
}

func (w *structWalk) shouldFill(field reflect.Value, tag string) bool {
	switch field.Kind() {
	case reflect.Pointer:
		return field.IsNil() || !w.cfg.NilOnlyScalarPointers || !isScalar(field.Type().Elem().Kind())
	case reflect.Map, reflect.Slice:
		return field.Len() == 0 || tag == diveTagValue
	default:
		return !isScalar(field.Kind()) || field.IsZero()
	}
}

func isStructElement(t reflect.Type) bool {
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t.Kind() == reflect.Struct
}

func (w *structWalk) fillElement(path string, elem reflect.Value) error {
	if elem.Kind() == reflect.Struct {
		elem = elem.Addr()
	}
	if elem.IsNil() {
		return nil
	}
	return w.fillStruct(path, elem, "")
}

func (w *structWalk) diveCollection(path string, field reflect.Value) error {
	if !isStructElement(field.Type().Elem()) {
		return fmt.Errorf("cannot dive into %s, expected struct elements in %s", path, field.Type())
	}
	if field.Kind() == reflect.Slice {
		for i := 0; i < field.Len(); i++ {
			if err := w.fillElement(fmt.Sprintf("%s[%d]", path, i), field.Index(i)); err != nil {
				return err
			}
		}
		return nil
	}
	// Map values are copied for writeback, so detect cycles using the map itself.
	node := structNode{typ: field.Type(), addr: field.Pointer()}
	if w.activeNodes[node] {
		return nil
	}
	w.activeNodes[node] = true
	defer delete(w.activeNodes, node)

	iter := field.MapRange()
	for iter.Next() {
		key, elem := iter.Key(), iter.Value()
		elemPath := fmt.Sprintf("%s[%v]", path, key.Interface())
		if elem.Kind() == reflect.Pointer {
			if err := w.fillElement(elemPath, elem); err != nil {
				return err
			}
			continue
		}
		// Go cannot replace a map entry whose key contains NaN.
		if key.Interface() != key.Interface() {
			return fmt.Errorf("cannot update %s, map key does not equal itself", elemPath)
		}
		entry := reflect.New(elem.Type()).Elem()
		entry.Set(elem)
		if err := w.fillElement(elemPath, entry); err != nil {
			return err
		}
		field.SetMapIndex(key, entry)
	}
	return nil
}

func (w *structWalk) setValue(path string, fieldValue reflect.Value, value string) error {
	switch fieldValue.Type().Kind() {
	case reflect.Map, reflect.Slice:
		if value == diveTagValue {
			return w.diveCollection(path, fieldValue)
		}
		if !fieldValue.IsNil() {
			return nil
		}
		parsed := reflect.New(fieldValue.Type())
		if err := json.Unmarshal([]byte(value), parsed.Interface()); err != nil {
			return fmt.Errorf("cannot set default value for %s: %w", path, err)
		}
		fieldValue.Set(parsed.Elem())
	case reflect.String:
		fieldValue.SetString(value)
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		i, err := strconv.ParseInt(value, 10, fieldValue.Type().Bits())
		if err != nil {
			return fmt.Errorf("cannot set default value for %s, parse %s to %s failed", path, value, fieldValue.Type().String())
		}
		fieldValue.SetInt(i)
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		i, err := strconv.ParseUint(value, 10, fieldValue.Type().Bits())
		if err != nil {
			return fmt.Errorf("cannot set default value for %s, parse %s to %s failed", path, value, fieldValue.Type().String())
		}
		fieldValue.SetUint(i)
	case reflect.Float32, reflect.Float64:
		f, err := strconv.ParseFloat(value, fieldValue.Type().Bits())
		if err != nil {
			return fmt.Errorf("cannot set default value for %s, parse %s to %s failed", path, value, fieldValue.Type().String())
		}
		fieldValue.SetFloat(f)
	case reflect.Bool:
		b, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("cannot set default value for %s, parse %s to %s failed", path, value, fieldValue.Type().String())
		}
		fieldValue.SetBool(b)
	default:
		return fmt.Errorf("cannot set default value for %s, no suitable default setter for %s", path, fieldValue.Type().String())
	}
	return nil
}

func applySetters(path string, fieldValue reflect.Value, value string, setters []DefaultSetter) (set bool, err error) {
	for _, setter := range setters {
		set, err = setter(path, fieldValue, value)
		if err != nil {
			return set, err
		}
		if set {
			return set, err
		}
	}
	return false, nil
}

func path(deepName, name string) string {
	if deepName == "" {
		return name
	}
	return deepName + "." + name
}
