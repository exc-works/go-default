package go_default

import (
	"reflect"
	"strings"
	"time"
)

// DefaultProvider produces default text for one field. The result goes directly
// to the setters, even if it looks like another provider reference.
type DefaultProvider func() (string, error)

// ProviderParser identifies a provider reference in a complete tag value.
// Return false to keep the original value as literal text.
type ProviderParser func(tag string) (name string, ok bool)

// WithProvider enables provider lookup and registers a named function for this
// call to Struct. Explicit registrations override built-ins.
func WithProvider(name string, provider DefaultProvider) Option {
	return func(cfg *Config) {
		if cfg.Providers == nil {
			cfg.Providers = make(map[string]DefaultProvider)
		}
		cfg.Providers[name] = provider
	}
}

// WithBuiltinProviders enables all providers returned by BuiltinProviders.
// The default reference syntax is ${name}.
func WithBuiltinProviders() Option {
	return func(cfg *Config) {
		providers := BuiltinProviders()
		for name, provider := range cfg.Providers {
			providers[name] = provider
		}
		cfg.Providers = providers
	}
}

// WithProviderParser replaces the reference syntax for all registered providers.
// A nil parser disables lookup. The reserved traversal tag "dive" bypasses parsing.
func WithProviderParser(parser ProviderParser) Option {
	return func(cfg *Config) {
		cfg.ProviderParser = parser
	}
}

// WithProviderDelimiters recognizes a single name enclosed by open and close.
// Either delimiter may be empty for one-sided syntax. Two empty delimiters
// disable lookup. The last parser or delimiter option wins.
func WithProviderDelimiters(open, close string) Option {
	return WithProviderParser(delimitedProvider(open, close))
}

func delimitedProvider(open, close string) ProviderParser {
	if open == "" && close == "" {
		return nil
	}
	return func(tag string) (string, bool) {
		if len(tag) <= len(open)+len(close) || !strings.HasPrefix(tag, open) || !strings.HasSuffix(tag, close) {
			return "", false
		}
		name := tag[len(open) : len(tag)-len(close)]
		if (open != "" && strings.Contains(name, open)) || (close != "" && strings.Contains(name, close)) {
			return "", false
		}
		return name, true
	}
}

func (cfg *Config) providerName(tag string) (string, bool) {
	if len(cfg.Providers) == 0 || cfg.ProviderParser == nil || tag == diveTagValue {
		return "", false
	}
	return cfg.ProviderParser(tag)
}

// shouldFill also admits populated fields for traversal and type-specific
// setters. Avoid running providers for values those setters would preserve.
func needsProvider(field reflect.Value) bool {
	if field.Kind() == reflect.Pointer && !field.IsNil() {
		if field.Type().Implements(textUnmarshalerType) || field.Elem().Kind() == reflect.Struct {
			return false
		}
		field = field.Elem()
	}
	switch field.Type() {
	case reflect.TypeOf(time.Time{}):
		return field.Interface().(time.Time).IsZero()
	case reflect.TypeOf([]byte{}):
		return field.Len() == 0
	}
	return field.IsZero()
}
