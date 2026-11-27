package updateproxy

import (
	"dst-admin-go/internal/config"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestSelectionPersistsAndRedactsCredentials(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("automatic proxychains launcher is Linux only")
	}
	cfg := &config.Config{DataDir: t.TempDir(), UpdateProxy: config.UpdateProxy{
		WorkshopHTTP: "http://fallback.invalid:8080",
	}}
	defer func() {
		active.Store(nil)
		settingsFile = ""
	}()
	InitSettings(cfg)
	selection := Selection{Mode: "socks5", SOCKS: "socks5h://user:secret@127.0.0.1:1080"}
	if err := SaveSelection(selection); err != nil {
		t.Fatal(err)
	}
	want := Status{Mode: "socks5", Node: "socks5h://127.0.0.1:1080"}
	if got := CurrentStatus(); got != want {
		t.Fatalf("status: %#v", got)
	}
	info, err := os.Stat(filepath.Join(cfg.DataDir, "update-proxy.json"))
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("settings permissions: %v", info.Mode().Perm())
	}
	InitSettings(cfg)
	if got := CurrentStatus(); got != want {
		t.Fatalf("restored status: %#v", got)
	}
	if err := SaveSelection(Selection{Mode: "socks5", SOCKS: "invalid"}); err == nil || CurrentStatus() != want {
		t.Fatal("invalid settings changed active configuration")
	}
	if err := SaveSelection(Selection{Mode: "direct"}); err != nil {
		t.Fatal(err)
	}
	if current().transport.Proxy != nil || current().config.SOCKS5 != "" {
		t.Fatal("explicit direct did not disable proxies")
	}
	if err := SaveSelection(Selection{Mode: "config"}); err != nil {
		t.Fatal(err)
	}
	if current().config.WorkshopHTTP != cfg.UpdateProxy.WorkshopHTTP {
		t.Fatal("did not restore yaml configuration")
	}
}

func TestWebSOCKS5AllowsOnlyLocalIPv4(t *testing.T) {
	for _, host := range []string{"localhost", "127.0.0.1", "10.0.0.1", "172.31.3.1", "192.168.196.186"} {
		u, err := parseWebSOCKS5("socks5h://" + host + ":1080")
		if err != nil {
			t.Errorf("%s: %v", host, err)
		} else if host == "localhost" && u.Hostname() != "127.0.0.1" {
			t.Errorf("localhost was not pinned: %s", u.Host)
		}
	}
	for _, host := range []string{"8.8.8.8", "172.32.0.1", "100.64.0.1", "0.0.0.0", "169.254.169.254", "proxy.lan", "localhost.", "[::1]", "[::ffff:127.0.0.1]"} {
		if _, err := parseWebSOCKS5("socks5h://" + host + ":1080"); err == nil {
			t.Errorf("accepted disallowed proxy host %s", host)
		}
	}
}

func TestPreviouslySavedPublicProxyBlocksUpdates(t *testing.T) {
	cfg := &config.Config{DataDir: t.TempDir()}
	defer func() {
		active.Store(nil)
		settingsFile = ""
	}()
	if err := os.WriteFile(filepath.Join(cfg.DataDir, "update-proxy.json"),
		[]byte(`{"mode":"socks5","socks":"socks5h://8.8.8.8:1080"}`), 0600); err != nil {
		t.Fatal(err)
	}
	InitSettings(cfg)
	if CurrentStatus().Mode != "blocked" {
		t.Fatalf("status: %#v", CurrentStatus())
	}
	if _, err := current().transport.Proxy(nil); err != errBlockedProxy {
		t.Fatalf("Workshop request should be blocked: %v", err)
	}
	if _, err := RunSteamCMD(t.TempDir(), 0); err != errBlockedProxy {
		t.Fatalf("SteamCMD should be blocked: %v", err)
	}
}
