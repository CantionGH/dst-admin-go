package updateproxy

import (
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"dst-admin-go/internal/config"
)

func invalidWorkshopProxy(*http.Request) (*url.URL, error) {
	return nil, errors.New("updateProxy.workshopHttp 不是有效的 HTTP(S) 或 SOCKS5 代理 URL")
}

func transportFor(cfg config.UpdateProxy) *http.Transport {
	if strings.TrimSpace(cfg.WorkshopHTTP) != "" {
		return newWorkshopTransport(cfg.WorkshopHTTP)
	}
	if strings.TrimSpace(cfg.SOCKS5) != "" {
		if _, err := parseSOCKS5(cfg.SOCKS5); err != nil {
			t := newWorkshopTransport("")
			t.Proxy = invalidWorkshopProxy
			return t
		}
	}
	return newWorkshopTransport(cfg.SOCKS5)
}

// WorkshopClient does not change the default transport or process environment.
func WorkshopClient(timeout time.Duration) *http.Client {
	return &http.Client{Transport: current().transport, Timeout: timeout}
}

func newWorkshopTransport(raw string) *http.Transport {
	t := http.DefaultTransport.(*http.Transport).Clone()
	// An empty setting is explicitly direct, independent of the panel's environment.
	t.Proxy = nil
	if raw = strings.TrimSpace(raw); raw == "" {
		return t
	}
	proxy, err := url.Parse(raw)
	if err != nil || proxy.Hostname() == "" || proxy.Opaque != "" ||
		(proxy.Path != "" && proxy.Path != "/") || proxy.RawQuery != "" || proxy.Fragment != "" {
		t.Proxy = invalidWorkshopProxy
		return t
	}
	switch proxy.Scheme {
	case "http", "https", "socks5", "socks5h":
		t.Proxy = http.ProxyURL(proxy)
	default:
		t.Proxy = invalidWorkshopProxy
	}
	return t
}
