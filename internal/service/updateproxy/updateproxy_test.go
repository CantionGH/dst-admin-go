package updateproxy

import (
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"strings"
	"testing"
)

func TestSOCKSLauncherConfig(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("automatic proxychains launcher is Linux only")
	}
	for _, raw := range []string{
		"http://proxy.example:1080",
		"socks5h://proxy.example",
		"socks5://user:bad%0Apass@proxy.example:1080",
	} {
		if _, err := parseSOCKS5(raw); err == nil {
			t.Errorf("accepted invalid proxy URL %q", raw)
		}
	}
	args, cleanup, err := socksLauncher("socks5h://user:pass@127.0.0.1:1080")
	if err != nil {
		t.Fatal(err)
	}
	defer cleanup()
	name := args[len(args)-1]
	info, err := os.Stat(name)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("proxy config permissions: %v", info.Mode().Perm())
	}
	data, err := os.ReadFile(name)
	if err != nil || !strings.Contains(string(data), "proxy_dns\n\n[ProxyList]\nsocks5 127.0.0.1 1080 user pass\n") {
		t.Fatalf("unexpected temporary config: %q, %v", data, err)
	}
	cleanup()
	if _, err := os.Stat(name); !os.IsNotExist(err) {
		t.Fatalf("temporary config not removed: %v", err)
	}
}

func TestWorkshopProxyIsScoped(t *testing.T) {
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "workshop.invalid" {
			t.Errorf("proxy received target %q", r.URL.Host)
		}
		_, _ = io.WriteString(w, "proxied")
	}))
	defer proxy.Close()

	client := &http.Client{Transport: newWorkshopTransport(proxy.URL)}
	resp, err := client.Get("http://workshop.invalid/item")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(resp.Body)
	if err != nil || string(data) != "proxied" {
		t.Fatalf("got %q, %v", data, err)
	}
	if newWorkshopTransport("").Proxy != nil {
		t.Fatal("empty configuration must be direct")
	}
	if _, err := newWorkshopTransport("ftp://invalid.example").Proxy(nil); err == nil {
		t.Fatal("invalid proxy must not fall back to direct")
	}
}

func TestSteamCMDLauncherArguments(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "steam install")
	if err := os.Mkdir(dir, 0755); err != nil {
		t.Fatal(err)
	}
	var steam string
	if runtime.GOOS == "windows" {
		steam = filepath.Join(dir, "steamcmd.exe")
	} else {
		steam = filepath.Join(dir, "steamcmd.sh")
		if err := os.WriteFile(steam, nil, 0755); err != nil {
			t.Fatal(err)
		}
	}
	launcher, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	params := []string{"+force_install_dir", filepath.Join(dir, "game files"), "+quit"}
	cmd, err := steamCMD(dir, 0, []string{launcher, "--test-launcher"}, params...)
	if err != nil {
		t.Fatal(err)
	}
	want := append([]string{launcher, "--test-launcher", steam}, params...)
	if !reflect.DeepEqual(cmd.Args, want) || cmd.Dir != dir || cmd.Env != nil {
		t.Fatalf("unexpected command: %+v", cmd)
	}
	direct, err := steamCMD(dir, 0, nil, params...)
	if err != nil || direct.Path != steam {
		t.Fatalf("unexpected direct command: %+v, %v", direct, err)
	}
}
