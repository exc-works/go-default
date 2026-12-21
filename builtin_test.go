package go_default

import (
	"errors"
	"net"
	"os"
	"runtime"
	"testing"
	"time"

	"github.com/stretchr/testify/require"
)

func TestUUIDProvider(t *testing.T) {
	var cfg struct {
		First  string  `default:"[[uuid]]"`
		Second *string `default:"[[uuid]]"`
	}
	opts := []Option{WithBuiltinProviders(), WithProviderDelimiters("[[", "]]")}
	require.NoError(t, Struct(&cfg, opts...))
	const pattern = "^[0-9a-f]{8}-[0-9a-f]{4}-4[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$"
	require.Regexp(t, pattern, cfg.First)
	require.Regexp(t, pattern, *cfg.Second)
	require.NotEqual(t, cfg.First, *cfg.Second)
	first, second := cfg.First, *cfg.Second
	require.NoError(t, Struct(&cfg, opts...))
	require.Equal(t, first, cfg.First)
	require.Equal(t, second, *cfg.Second)
}

func TestRuntimeAndTimeProviders(t *testing.T) {
	var cfg struct {
		OS      string `default:"${goos}"`
		Arch    string `default:"${goarch}"`
		Version string `default:"${goVersion}"`
		Parent  int    `default:"${ppid}"`
		UTC     string `default:"${utcNow}"`
		Date    string `default:"${date}"`
		Seconds int64  `default:"${unix}"`
		Millis  int64  `default:"${unixMilli}"`
		Micros  int64  `default:"${unixMicro}"`
		Nanos   int64  `default:"${unixNano}"`
	}
	before := time.Now()
	require.NoError(t, Struct(&cfg, WithBuiltinProviders()))
	after := time.Now()
	require.Equal(t, runtime.GOOS, cfg.OS)
	require.Equal(t, runtime.GOARCH, cfg.Arch)
	require.Equal(t, runtime.Version(), cfg.Version)
	require.Equal(t, os.Getppid(), cfg.Parent)
	require.Contains(t, []string{before.Format("2006-01-02"), after.Format("2006-01-02")}, cfg.Date)
	utc, err := time.Parse(time.RFC3339Nano, cfg.UTC)
	require.NoError(t, err)
	require.Equal(t, time.UTC, utc.Location())
	require.WithinRange(t, utc, before, after)
	for _, stamp := range []struct{ value, min, max int64 }{
		{cfg.Seconds, before.Unix(), after.Unix()},
		{cfg.Millis, before.UnixMilli(), after.UnixMilli()},
		{cfg.Micros, before.UnixMicro(), after.UnixMicro()},
		{cfg.Nanos, before.UnixNano(), after.UnixNano()},
	} {
		require.GreaterOrEqual(t, stamp.value, stamp.min)
		require.LessOrEqual(t, stamp.value, stamp.max)
	}
}

func TestPathProviders(t *testing.T) {
	providers := BuiltinProviders()
	for name, read := range map[string]DefaultProvider{
		"cwd": os.Getwd, "executable": os.Executable, "homeDir": os.UserHomeDir,
		"cacheDir": os.UserCacheDir, "configDir": os.UserConfigDir,
	} {
		want, err := read()
		got, gotErr := providers[name]()
		if err != nil {
			require.Error(t, gotErr)
			continue
		}
		require.NoError(t, gotErr)
		require.Equal(t, want, got)
	}
}

func TestNetworkProviders(t *testing.T) {
	mac := net.HardwareAddr{2, 3, 4, 5, 6, 7}
	interfaces := []net.Interface{
		{Index: 5, Flags: net.FlagUp, HardwareAddr: net.HardwareAddr{2, 3, 4, 5, 6, 8}},
		{Index: 1, Flags: net.FlagLoopback | net.FlagUp, HardwareAddr: mac},
		{Index: 2, HardwareAddr: mac},
		{Index: 3, Flags: net.FlagUp, HardwareAddr: make(net.HardwareAddr, 6)},
		{Index: 4, Flags: net.FlagUp, HardwareAddr: mac},
	}
	addrs := func(iface *net.Interface) ([]net.Addr, error) {
		switch iface.Index {
		case 3:
			return nil, errors.New("interface disappeared")
		case 4:
			return []net.Addr{
				&net.IPNet{IP: net.ParseIP("127.0.0.1")},
				&net.IPNet{IP: net.ParseIP("169.254.0.1")},
				&net.IPNet{IP: net.ParseIP("fe80::1")},
				&net.IPAddr{IP: net.ParseIP("::1")},
				&net.IPNet{IP: net.ParseIP("192.168.1.20")},
				&net.IPAddr{IP: net.ParseIP("fd00::20")},
			}, nil
		default:
			t.Fatalf("unexpected lookup on interface %d", iface.Index)
			return nil, nil
		}
	}
	for kind, want := range map[string]string{"ipv4": "192.168.1.20", "ipv6": "fd00::20", "mac": "02:03:04:05:06:07"} {
		require.NotNil(t, BuiltinProviders()[kind])
		got, err := networkValue(kind, interfaces, addrs)
		require.NoError(t, err)
		require.Equal(t, want, got)
		_, err = networkValue(kind, nil, addrs)
		require.ErrorContains(t, err, kind)
	}
}

func TestNetworkProviderFailure(t *testing.T) {
	cause := errors.New("unavailable")
	var cfg struct {
		IP *net.IPAddr `default:"${ipv6}"`
	}
	err := Struct(&cfg, WithBuiltinProviders(), WithProvider("ipv6", func() (string, error) {
		return networkValue("ipv6", []net.Interface{{Flags: net.FlagUp}}, func(*net.Interface) ([]net.Addr, error) {
			return nil, cause
		})
	}))
	require.ErrorIs(t, err, cause)
	require.ErrorContains(t, err, "ipv6")
	require.ErrorContains(t, err, "IP")
	require.Nil(t, cfg.IP)
}
