package update

import (
	"dst-admin-go/internal/service/dstConfig"
	"dst-admin-go/internal/service/updateproxy"
	"errors"
	"fmt"
	"log"
	"path/filepath"
	"strings"
)

type Update interface {
	Update(clusterName string) error
}

func runGameUpdate(clusterName string, cfg dstConfig.DstConfig) error {
	args, err := gameUpdateArgs(cfg)
	if err != nil {
		return err
	}
	log.Println("正在更新游戏", "cluster:", clusterName)
	output, err := updateproxy.RunSteamCMD(cfg.Steamcmd, cfg.Bin, args...)
	if len(output) > 0 {
		log.Print(string(output))
	}
	if err != nil {
		return fmt.Errorf("SteamCMD 游戏更新失败: %w", err)
	}
	if !strings.Contains(string(output), "Success! App '343050'") {
		return errors.New("SteamCMD 未报告游戏更新成功，请查看面板日志")
	}
	return nil
}

func gameUpdateArgs(cfg dstConfig.DstConfig) ([]string, error) {
	dir := cfg.Force_install_dir
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("未配置饥荒服务端安装目录")
	}
	if cfg.Beta == 1 {
		dir += "-beta"
	}
	dir, err := filepath.Abs(dir)
	if err != nil {
		return nil, err
	}
	args := []string{"+force_install_dir", dir, "+login", "anonymous", "+app_update", "343050"}
	if cfg.Beta == 1 {
		args = append(args, "-beta", "updatebeta")
	}
	return append(args, "validate", "+quit"), nil
}
