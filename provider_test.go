package go_default

import (
	"errors"
	"math/big"
	"os"
	"reflect"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestProviderSyntax(t *testing.T) {
	type config struct {
		Default  string `default:"${numCPU}"`
		Custom   string `default:"[[numCPU]]"`
		Prefix   string `default:"@numCPU"`
		Partial  string `default:"worker-[[numCPU]]"`
		Multiple string `default:"[[numCPU]][[numCPU]]"`
		Empty    string `default:"[[]]"`
	}
	literal := config{"${numCPU}", "[[numCPU]]", "@numCPU", "worker-[[numCPU]]", "[[numCPU]][[numCPU]]", "[[]]"}
	cpu := strconv.Itoa(runtime.NumCPU())
	for _, tc := range []struct {
		name string
		opts []Option
		want func(*config)
	}{
		{"disabled", nil, nil},
		{"syntax alone", []Option{WithProviderDelimiters("[[", "]]")}, nil},
		{"default", []Option{WithBuiltinProviders()}, func(c *config) { c.Default = cpu }},
		{"custom", []Option{WithProviderDelimiters("[[", "]]"), WithBuiltinProviders()}, func(c *config) { c.Custom = cpu }},
		{"prefix", []Option{WithBuiltinProviders(), WithProviderDelimiters("@", "")}, func(c *config) { c.Prefix = cpu }},
		{"disabled parser", []Option{WithBuiltinProviders(), WithProviderParser(nil)}, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var got config
			want := literal
			if tc.want != nil {
				tc.want(&want)
			}
			require.NoError(t, Struct(&got, tc.opts...))
			require.Equal(t, want, got)
		})
	}
}

func TestProviderParser(t *testing.T) {
	type server struct {
		Workers *int32        `cfg:"cpu()"`
		Delay   time.Duration `cfg:"delay()"`
		Literal string        `cfg:"${numCPU}"`
		Raw     string        `cfg:"raw()"`
	}
	cfg := struct {
		Servers []server `cfg:"dive"`
	}{[]server{{}}}
	parser := func(tag string) (string, bool) {
		require.NotEqual(t, "dive", tag)
		if tag == "cpu()" {
			return "numCPU", true
		}
		return strings.TrimSuffix(tag, "()"), strings.HasSuffix(tag, "()")
	}
	calls := 0
	err := Struct(&cfg, WithTagName("cfg"),
		WithProvider("numCPU", func() (string, error) { calls++; return "8", nil }),
		WithBuiltinProviders(),
		WithProvider("delay", func() (string, error) { return "30s", nil }),
		WithProvider("raw", func() (string, error) { return "cpu()", nil }),
		WithProviderParser(parser))
	require.NoError(t, err)
	require.Equal(t, 1, calls)
	require.EqualValues(t, 8, *cfg.Servers[0].Workers)
	require.Equal(t, 30*time.Second, cfg.Servers[0].Delay)
	require.Equal(t, "${numCPU}", cfg.Servers[0].Literal)
	require.Equal(t, "cpu()", cfg.Servers[0].Raw)
}

func TestBuiltinProviders(t *testing.T) {
	var cfg struct {
		CPU      int       `default:"${numCPU}"`
		Parallel int       `default:"${gomaxprocs}"`
		Hostname string    `default:"${hostname}"`
		Time     time.Time `default:"${now}"`
		PID      int       `default:"${pid}"`
		TempDir  string    `default:"${tempDir}"`
	}
	require.NoError(t, Struct(&cfg, WithBuiltinProviders()))
	require.Equal(t, runtime.NumCPU(), cfg.CPU)
	require.Equal(t, runtime.GOMAXPROCS(0), cfg.Parallel)
	host, err := os.Hostname()
	require.NoError(t, err)
	require.Equal(t, host, cfg.Hostname)
	require.False(t, cfg.Time.IsZero())
	require.Equal(t, os.Getpid(), cfg.PID)
	require.Equal(t, os.TempDir(), cfg.TempDir)
}

func TestProviderPresence(t *testing.T) {
	calls := 0
	opt := WithProvider("value", func() (string, error) {
		calls++
		return "42", nil
	})
	port := 8080
	cfg := struct {
		Port   *int           `default:"${value}"`
		Zero   *int           `default:"${value}"`
		Name   string         `default:"${value}"`
		Time   time.Time      `default:"${value}"`
		Number *big.Int       `default:"${value}"`
		Ports  []int          `default:"${value}"`
		Labels map[string]int `default:"${value}"`
	}{&port, new(int), "existing", time.Now(), new(big.Int), []int{}, map[string]int{}}
	require.NoError(t, Struct(&cfg, opt, WithNilOnlyScalarPointers()))
	require.Zero(t, calls)
	require.NoError(t, Struct(&cfg, opt))
	require.Equal(t, 42, *cfg.Zero)
	require.Equal(t, 8080, port)
	require.NoError(t, Struct(&cfg, opt))
	require.Equal(t, 1, calls)
}

func TestProviderSetters(t *testing.T) {
	var cfg struct {
		Bytes []byte    `default:"${data}"`
		Time  time.Time `default:"${now}"`
		Name  string    `default:"${name}"`
	}
	cfg.Bytes = []byte{}
	cfg.Time = time.Time{}.In(time.FixedZone("test", 3600))
	setter := func(_ string, field reflect.Value, value string) (bool, error) {
		if field.Kind() != reflect.String {
			return false, nil
		}
		field.SetString(strings.ToUpper(value))
		return true, nil
	}
	err := Struct(&cfg, WithBuiltinProviders(),
		WithProvider("data", func() (string, error) { return "0x1234", nil }),
		WithProvider("name", func() (string, error) { return "example", nil }),
		WithSetters(append(DefaultSetters(), setter)...))
	require.NoError(t, err)
	require.Equal(t, []byte{0x12, 0x34}, cfg.Bytes)
	require.False(t, cfg.Time.IsZero())
	require.Equal(t, "EXAMPLE", cfg.Name)
}

func TestProviderErrors(t *testing.T) {
	type worker struct {
		Count *int `default:"[[workers]]"`
	}
	cfg := struct {
		Pool []worker `default:"dive"`
	}{[]worker{{}}}
	refs := WithProviderDelimiters("[[", "]]")
	err := Struct(&cfg, refs, WithBuiltinProviders())
	require.ErrorContains(t, err, "Pool[0].Count")
	require.ErrorContains(t, err, "workers")
	cause := errors.New("unavailable")
	err = Struct(&cfg, refs, WithProvider("workers", func() (string, error) { return "", cause }))
	require.ErrorIs(t, err, cause)
	require.ErrorContains(t, err, "Pool[0].Count")
	require.ErrorContains(t, err, "workers")
	require.Nil(t, cfg.Pool[0].Count)
	err = Struct(&cfg, refs, WithProvider("workers", func() (string, error) { return "invalid", nil }))
	require.ErrorContains(t, err, "Pool[0].Count")
	require.Nil(t, cfg.Pool[0].Count)
}
