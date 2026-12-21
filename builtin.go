package go_default

import (
	"bytes"
	"crypto/rand"
	"fmt"
	"net"
	"os"
	"runtime"
	"sort"
	"strconv"
	"time"
)

// BuiltinProviders returns a fresh map. The functions read their values when
// called, so registering all providers does not require network access.
func BuiltinProviders() map[string]DefaultProvider {
	return map[string]DefaultProvider{
		"uuid":     uuidV4,
		"ipv4":     networkProvider("ipv4"),
		"ipv6":     networkProvider("ipv6"),
		"mac":      networkProvider("mac"),
		"hostname": os.Hostname,

		"numCPU":     func() (string, error) { return strconv.Itoa(runtime.NumCPU()), nil },
		"gomaxprocs": func() (string, error) { return strconv.Itoa(runtime.GOMAXPROCS(0)), nil },
		"goos":       func() (string, error) { return runtime.GOOS, nil },
		"goarch":     func() (string, error) { return runtime.GOARCH, nil },
		"goVersion":  func() (string, error) { return runtime.Version(), nil },
		"pid":        func() (string, error) { return strconv.Itoa(os.Getpid()), nil },
		"ppid":       func() (string, error) { return strconv.Itoa(os.Getppid()), nil },

		"now":       func() (string, error) { return time.Now().Format(time.RFC3339Nano), nil },
		"utcNow":    func() (string, error) { return time.Now().UTC().Format(time.RFC3339Nano), nil },
		"date":      func() (string, error) { return time.Now().Format("2006-01-02"), nil },
		"unix":      func() (string, error) { return strconv.FormatInt(time.Now().Unix(), 10), nil },
		"unixMilli": func() (string, error) { return strconv.FormatInt(time.Now().UnixMilli(), 10), nil },
		"unixMicro": func() (string, error) { return strconv.FormatInt(time.Now().UnixMicro(), 10), nil },
		"unixNano":  func() (string, error) { return strconv.FormatInt(time.Now().UnixNano(), 10), nil },

		"cwd":        os.Getwd,
		"executable": os.Executable,
		"homeDir":    os.UserHomeDir,
		"cacheDir":   os.UserCacheDir,
		"configDir":  os.UserConfigDir,
		"tempDir":    func() (string, error) { return os.TempDir(), nil },
	}
}

func uuidV4() (string, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return "", err
	}
	id[6] = id[6]&0x0f | 0x40 // Version 4
	id[8] = id[8]&0x3f | 0x80 // RFC 9562 variant
	return fmt.Sprintf("%x-%x-%x-%x-%x", id[:4], id[4:6], id[6:8], id[8:10], id[10:]), nil
}

func networkProvider(kind string) DefaultProvider {
	return func() (string, error) {
		interfaces, err := net.Interfaces()
		if err != nil {
			return "", err
		}
		return networkValue(kind, interfaces, (*net.Interface).Addrs)
	}
}

func networkValue(kind string, interfaces []net.Interface, addrs func(*net.Interface) ([]net.Addr, error)) (string, error) {
	sort.Slice(interfaces, func(i, j int) bool { return interfaces[i].Index < interfaces[j].Index })
	var lookupErr error
	for i := range interfaces {
		iface := &interfaces[i]
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		if kind == "mac" {
			mac := iface.HardwareAddr
			if len(mac) == 6 && mac[0]&1 == 0 && !bytes.Equal(mac, make([]byte, 6)) {
				return mac.String(), nil
			}
			continue
		}
		addresses, err := addrs(iface)
		if err != nil {
			lookupErr = fmt.Errorf("reading addresses on %s: %w", iface.Name, err)
			continue
		}
		for _, addr := range addresses {
			var ip net.IP
			switch a := addr.(type) {
			case *net.IPNet:
				ip = a.IP
			case *net.IPAddr:
				ip = a.IP
			}
			isIPv4 := ip.To4() != nil
			if ip.IsGlobalUnicast() && isIPv4 == (kind == "ipv4") {
				return ip.String(), nil
			}
		}
	}
	if lookupErr != nil {
		return "", lookupErr
	}
	return "", fmt.Errorf("no usable %s address on active non-loopback interfaces", kind)
}
