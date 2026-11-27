package updateproxy

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
)

var steamCMDLock sync.Mutex

// RunSteamCMD runs at most one SteamCMD job per panel, including its bootstrap.
func RunSteamCMD(dir string, bin int, args ...string) ([]byte, error) {
	if !steamCMDLock.TryLock() {
		return nil, errors.New("另一个 SteamCMD 更新或下载正在运行")
	}
	defer steamCMDLock.Unlock()

	state := current()
	if state.status.Mode == "blocked" {
		return nil, errBlockedProxy
	}
	cfg := state.config
	launcher := cfg.SteamCMDLauncher
	if len(launcher) == 0 && strings.TrimSpace(cfg.SOCKS5) != "" {
		generated, cleanup, err := socksLauncher(cfg.SOCKS5)
		if err != nil {
			return nil, err
		}
		defer cleanup()
		launcher = generated
	}
	cmd, err := steamCMD(dir, bin, launcher, args...)
	if err != nil {
		return nil, err
	}
	return cmd.CombinedOutput()
}

func steamCMD(dir string, bin int, launcher []string, args ...string) (*exec.Cmd, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("未配置 SteamCMD 目录")
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}

	command := []string{filepath.Join(dir, "steamcmd")}
	switch {
	case runtime.GOOS == "windows":
		command[0] = filepath.Join(dir, "steamcmd.exe")
	case bin == 86:
		box, err := exec.LookPath("box86")
		if err != nil {
			return nil, err
		}
		command = []string{box, filepath.Join(dir, "linux32", "steamcmd")}
	default:
		script := filepath.Join(dir, "steamcmd.sh")
		if info, err := os.Stat(script); err == nil && !info.IsDir() {
			command[0] = script
		}
	}
	if len(launcher) > 0 {
		if strings.TrimSpace(launcher[0]) == "" {
			return nil, errors.New("updateProxy.steamcmdLauncher 的程序名不能为空")
		}
		command = append(append([]string(nil), launcher...), command...)
	}
	cmd := exec.Command(command[0], append(command[1:], args...)...)
	if cmd.Err != nil {
		return nil, fmt.Errorf("无法启动 SteamCMD 或配置的更新代理启动器: %w", cmd.Err)
	}
	cmd.Dir = dir
	return cmd, nil
}
