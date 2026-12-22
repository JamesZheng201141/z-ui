# z-ui 1.2.2
支持多协议多用户的 xray 面板

# 功能介绍
- 系统状态监控
- 支持多用户多协议，网页可视化操作
- 支持的协议：vmess、vless、trojan、shadowsocks、dokodemo-door、socks、http
- 支持配置更多传输配置
- 流量统计，限制流量，限制到期时间
- 可自定义 xray 配置模板
- 支持 https 访问面板（自备域名 + ssl 证书）
- 更多高级配置项，详见面板

# 安装&升级
```
bash <(curl -Ls https://raw.githubusercontent.com/JamesZheng201141/z-ui/main/install.sh)
```

## 手动安装&升级
1. 首先从 https://github.com/JamesZheng201141/z-ui/releases 下载最新的压缩包，一般选择`amd64`架构
2. 然后将这个压缩包上传到服务器的`/root/`目录下，并使用`root`用户登录服务器

> 如果你的服务器 cpu 架构不是`amd64`，自行将命令中的`amd64`替换为其他架构

```
cd /root/
rm z-ui/ /usr/local/z-ui/ /usr/bin/z-ui -rf
tar zxvf z-ui-linux-amd64.tar.gz
chmod +x z-ui/z-ui z-ui/bin/xray-linux-* z-ui/z-ui.sh
cp z-ui/z-ui.sh /usr/bin/z-ui
cp -f z-ui/z-ui.service /etc/systemd/system/
mv z-ui/ /usr/local/
systemctl daemon-reload
systemctl enable z-ui
systemctl restart z-ui
```

## 建议系统
- CentOS 7+
- Ubuntu 16+
- Debian 8+

# 独立更新
z-ui 面板与 Xray Core 使用两条独立的更新链：

- `z-ui update`：从 `JamesZheng201141/z-ui` 的 GitHub Releases 更新 z-ui 面板，不修改 X-ray 版本。
- `z-ui xray`：从 `XTLS/Xray-core` 的 GitHub Releases 获取版本并切换 X-ray，不修改 z-ui 面板版本。

直接执行 `z-ui` 进入管理菜单，也可以分别选择“更新 z-ui”或“切换 X-ray 版本”。

# 常见问题
## 从 v2-ui 迁移
首先在安装了 v2-ui 的服务器上安装最新版 z-ui，然后使用以下命令进行迁移，将迁移本机 v2-ui 的`所有 inbound 账号数据`至 z-ui，`面板设置和用户名密码不会迁移`
> 迁移成功后请`关闭 v2-ui` 并且`重启 z-ui`，否则 v2-ui 的 inbound 会与 z-ui 的 inbound 会产生`端口冲突`
```
z-ui v2-ui
```
