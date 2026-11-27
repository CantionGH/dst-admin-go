# 只代理面板更新

登录面板后打开 `/api/settings/update-proxy/page`，可选择直连、SOCKS5 或沿用
`config.yml`。保存后新任务使用新设置，正在运行的 SteamCMD 不会切换连接，
无需重启面板。网页设置保存在面板数据目录的 `update-proxy.json`（权限
`0600`），优先于下方 YAML。节点凭据不回显；请使用 HTTPS 访问设置页。
网页填写的 SOCKS5 地址只接受 `localhost`（固定转为 `127.0.0.1`）、
回环 IPv4 或 RFC 1918 私网 IPv4。域名和公网 IP 不接受，即使域名当前解析到
私网也要填写 IP。旧网页设置若不符合新规则，会暂停使用这套设置的更新请求，
直到重新保存，不会自动回退直连。由服务器管理员维护的 `config.yml` 不受网页输入规则限制。

也可编辑面板工作目录下的 `config.yml`，然后重启面板加载配置：

```yaml
updateProxy:
  socks5: "socks5h://imop.agu.asia:11081"
```

- Linux 需安装 `proxychains4`，面板为每次 SteamCMD 任务生成仅当前用户可读写的临时配置；节点必须可解析为 IPv4。支持 `socks5://` 和 `socks5h://`，也支持 `socks5h://用户名:密码@主机:端口`。如果包含凭据，限制 `config.yml` 的读取权限，不要提交真实配置。
- `steamcmdLauncher` 是可选高级覆盖，对面板发起的 SteamCMD 自更新、饥荒专服更新 (`343050`) 和创意工坊下载 (`322330`) 生效。值是程序和参数的数组，不执行 shell。Windows 如需代理应配置该平台可用的启动器。
- `workshopHttp` 是可选高级覆盖，独立控制面板发起的创意工坊搜索、详情、模组更新检查和通过 HTTP 下载的旧版模组。支持 `http://`、`https://`、`socks5://` 和 `socks5h://`。三项均留空则直连。
- 不修改全局路由、环境变量或游戏启动命令。Master/Caves 的玩家连接、大厅注册，以及游戏进程启动时自行下载的模组，仍走原网络。Docker 构建及容器入口脚本自行执行的安装命令也不读此配置。

## 更换海外代理节点

- 海外 VPS 也加入 ZeroTier / WireGuard：填 `socks5h://私网IPv4:端口`，SOCKS5 只监听隧道地址。
- 海外服务提供 Shadowsocks、VLESS、Trojan 或订阅：由服务器上的代理客户端
  管理节点，让它只在 `127.0.0.1` 提供 SOCKS5 端口。面板填
  `socks5h://127.0.0.1:1080`（端口以实际配置为准）。不要把订阅 URL 填入面板，
  也不要为此开启全局 TUN 或修改默认路由。
- 普通 SOCKS5 本身不加密，不建议把 SOCKS5 端口裸露到公网。自有海外 VPS
  也可以通过 SSH 动态转发 `ssh -N -D 127.0.0.1:1080 user@海外VPS`
  建立加密的 TCP 通道，面板填写同一个本地地址。

## Linux 自定义启动器示例

安装 `proxychains4`，创建 `/etc/dst-steamcmd-proxy.conf`。通过
`getent ahostsv4 imop.agu.asia` 查询代理 IPv4，填入配置：

```ini
strict_chain
proxy_dns

[ProxyList]
socks5  <代理IPv4>  11081
```

如使用这份手写配置，设置：

```yaml
updateProxy:
  steamcmdLauncher: ["proxychains4", "-q", "-f", "/etc/dst-steamcmd-proxy.conf"]
```

首次在维护窗口测试，先确认没有独立运行的 SteamCMD。更新时用 `ss -tnp`
确认 SteamCMD 的连接目标，并检查面板日志确认 `343050` 更新成功。
`proxychains4` 仅代理其成功拦截的 TCP 连接，不是网络隔离；如果 Steam
登录失败或实际连接仍直达 CDN，改用只包裹 SteamCMD 的网络隔离启动器，
不要给整个面板或游戏进程套代理。此设置不改变 Nginx 的接口等待超时。
