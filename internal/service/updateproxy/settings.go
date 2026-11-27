package updateproxy

import (
	"dst-admin-go/internal/config"
	"encoding/json"
	"errors"
	"log"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
)

type Selection struct {
	Mode  string `json:"mode"`
	SOCKS string `json:"socks,omitempty"`
}

type Status struct {
	Mode    string `json:"mode"`
	Node    string `json:"node,omitempty"`
	Warning string `json:"warning,omitempty"`
}

type activeSettings struct {
	config    config.UpdateProxy
	status    Status
	transport *http.Transport
}

var (
	baseSettings activeSettings
	active       atomic.Pointer[activeSettings]
	settingsMu   sync.Mutex
	settingsFile string
)

var errBlockedProxy = errors.New("已保存的网页代理设置不再有效，请重新保存更新代理设置")

// InitSettings is called once at startup, before starting the scheduler or HTTP server.
func InitSettings(cfg *config.Config) {
	baseSettings = activeSettings{cfg.UpdateProxy, Status{Mode: "config"}, transportFor(cfg.UpdateProxy)}
	active.Store(&baseSettings)
	settingsFile = filepath.Join(cfg.DataDir, "update-proxy.json")
	raw, err := os.ReadFile(settingsFile)
	if os.IsNotExist(err) {
		return
	}
	var sel Selection
	if err == nil {
		err = json.Unmarshal(raw, &sel)
	}
	if err == nil {
		var next *activeSettings
		next, err = resolveSelection(sel)
		if err == nil {
			active.Store(next)
			return
		}
	}
	log.Print(errBlockedProxy)
	transport := newWorkshopTransport("")
	transport.Proxy = func(*http.Request) (*url.URL, error) { return nil, errBlockedProxy }
	active.Store(&activeSettings{
		status:    Status{Mode: "blocked", Warning: errBlockedProxy.Error()},
		transport: transport,
	})
}

var defaults = &activeSettings{status: Status{Mode: "config"}, transport: transportFor(config.UpdateProxy{})}

func current() *activeSettings {
	if s := active.Load(); s != nil {
		return s
	}
	return defaults
}

func CurrentStatus() Status { return current().status }

func resolveSelection(sel Selection) (*activeSettings, error) {
	cfg := config.UpdateProxy{}
	status := Status{Mode: sel.Mode}
	switch sel.Mode {
	case "config":
		return &baseSettings, nil
	case "direct":
	case "socks5":
		if runtime.GOOS != "linux" {
			return nil, errors.New("此平台请在 config.yml 配置自定义启动器")
		}
		u, err := parseWebSOCKS5(sel.SOCKS)
		if err != nil {
			return nil, err
		}
		status.Node = u.Scheme + "://" + u.Host
		cfg.SOCKS5 = u.String()
	default:
		return nil, errors.New("未知的更新代理模式")
	}
	return &activeSettings{cfg, status, transportFor(cfg)}, nil
}

func parseWebSOCKS5(raw string) (*url.URL, error) {
	u, err := parseSOCKS5(raw)
	if err != nil {
		return nil, err
	}
	host := u.Hostname()
	if strings.EqualFold(host, "localhost") {
		// Never resolve localhost from the system's DNS or hosts file.
		host = "127.0.0.1"
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.Is4() || !(ip.IsLoopback() || ip.IsPrivate()) {
		return nil, errors.New("网页只允许 localhost、127.0.0.0/8 或 RFC 1918 私网 IPv4；不接受公网 IP 或域名")
	}
	u.Host = net.JoinHostPort(ip.String(), u.Port())
	return u, nil
}

func SaveSelection(sel Selection) error {
	settingsMu.Lock()
	defer settingsMu.Unlock()
	if sel.Mode != "socks5" {
		sel.SOCKS = ""
	}
	next, err := resolveSelection(sel)
	if err != nil {
		return err
	}
	if sel.Mode == "socks5" {
		sel.SOCKS = next.config.SOCKS5
	}
	tmp, err := os.CreateTemp(filepath.Dir(settingsFile), ".update-proxy-*")
	if err != nil {
		return errors.New("无法写入更新代理设置")
	}
	defer os.Remove(tmp.Name())
	writeErr := json.NewEncoder(tmp).Encode(sel)
	closeErr := tmp.Close()
	if writeErr != nil || closeErr != nil || os.Rename(tmp.Name(), settingsFile) != nil {
		return errors.New("无法保存更新代理设置")
	}
	old := active.Swap(next)
	if old != nil && old != next {
		old.transport.CloseIdleConnections()
	}
	return nil
}
