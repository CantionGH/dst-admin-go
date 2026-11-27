package updateproxy

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/url"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"
	"unicode"
)

func parseSOCKS5(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil || (u.Scheme != "socks5" && u.Scheme != "socks5h") ||
		u.Hostname() == "" || u.Path != "" || u.RawQuery != "" || u.Fragment != "" {
		return nil, errors.New("updateProxy.socks5 必须为 socks5h://主机:端口")
	}
	port, err := strconv.Atoi(u.Port())
	if err != nil || port < 1 || port > 65535 {
		return nil, errors.New("updateProxy.socks5 必须指定有效端口")
	}
	if u.User != nil {
		password, ok := u.User.Password()
		valid := func(s string) bool {
			return s != "" && len(s) <= 255 && !strings.Contains(s, "#") &&
				strings.IndexFunc(s, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsControl(r) }) < 0
		}
		if !ok || !valid(u.User.Username()) || !valid(password) {
			return nil, errors.New("SOCKS5 用户名和密码不能为空，也不能包含空格、控制字符或 #")
		}
	}
	return u, nil
}

func socksLauncher(raw string) ([]string, func(), error) {
	if runtime.GOOS != "linux" {
		return nil, nil, errors.New("自动 SOCKS5 启动器只支持 Linux；此平台请配置 updateProxy.steamcmdLauncher")
	}
	u, err := parseSOCKS5(raw)
	if err != nil {
		return nil, nil, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	ips, err := net.DefaultResolver.LookupIP(ctx, "ip4", u.Hostname())
	if err != nil || len(ips) == 0 {
		return nil, nil, errors.New("无法解析 SOCKS5 代理的 IPv4 地址")
	}
	line := fmt.Sprintf("socks5 %s %s", ips[0], u.Port())
	if u.User != nil {
		password, _ := u.User.Password()
		line += " " + u.User.Username() + " " + password
	}
	file, err := os.CreateTemp("", "dst-steamcmd-proxy-*.conf")
	if err != nil {
		return nil, nil, err
	}
	cleanup := func() { _ = os.Remove(file.Name()) }
	_, writeErr := fmt.Fprintln(file, "strict_chain\nproxy_dns\n\n[ProxyList]\n"+line)
	closeErr := file.Close()
	if err := errors.Join(writeErr, closeErr); err != nil {
		cleanup()
		return nil, nil, err
	}
	return []string{"proxychains4", "-q", "-f", file.Name()}, cleanup, nil
}
