# z-ui 项目交接说明

本文供新会话或新的维护者快速接手。服务器地址、端口等环境信息不写入公开仓库，见本机被 Git 忽略的 `HANDOFF.local.md`。

## 0. 快速接手

- 当前正式版本为 `1.3.7`，对应标签 `v1.3.7`；下一步功能修改应从当前 `main` 继续。
- 新会话先完整阅读本文件，再阅读本机 `HANDOFF.local.md`；后者记录当前服务器入口和部署状态，且不会上传 GitHub。
- 前端源码内嵌在 Go 二进制中，修改 `web/` 下的模板、CSS 或 JS 后必须测试、发布新版本并更新服务器，不能只在本地改文件。
- z-ui 与 Xray 的两条更新链必须继续保持独立；修改 z-ui 时不得覆盖 Xray。
- 只改文档时只提交并推送 `main`；改代码后需要发布新版本时，必须同时升级 `config/version`、`README.md` 和交接文档中的当前版本。

## 1. 仓库与目录

- 维护仓库：<https://github.com/JamesZheng201141/z-ui>
- 本地维护目录：`/Users/jameszheng/Desktop/ZHX/z-ui/z-ui`
- 原始参考快照：`/Users/jameszheng/Desktop/ZHX/z-ui/x-ui-0.3.2`，只用于对照，不要直接修改。
- 当前版本：`1.3.7`
- 当前最新正式 Release：`v1.3.7`
- 默认分支：`main`
- 远端：`origin = https://github.com/JamesZheng201141/z-ui.git`

项目以经典 x-ui 0.3.2 源码为基础维护。后端是 Go + Gin + GORM + SQLite；前端是直接嵌入 Go 二进制的 Vue 2 + Ant Design Vue 1.7，没有 npm 构建链。修改 HTML、CSS 或 JS 后必须重新编译/发布，服务器不会自动读取本地源码。

## 2. 已完成的主要修改

### 品牌与安装

- Go 模块、内部导入、日志名、配置名和服务名统一为 `z-ui`。
- 程序默认数据库路径为 `/etc/z-ui/z-ui.db`。
- systemd 服务为 `z-ui.service`，安装目录为 `/usr/local/z-ui`，终端命令为 `/usr/bin/z-ui`。
- 内部 `/xui` 路由、`XUI_DEBUG` 和 `XUI_LOG_LEVEL` 为兼容性保留，不要随意改名。
- 一键安装命令：

```bash
bash <(curl -Ls https://raw.githubusercontent.com/JamesZheng201141/z-ui/main/install.sh)
```

### 账号与密码

- 终端 `z-ui` 菜单第 4 项可输入自定义用户名和密码，不再固定重置为 `admin/admin`。
- 网页“面板设置 → 用户设置”从数据库读取当前账号，并一次更新用户名和密码。
- `web/service/user.go`、`web/controller/setting.go` 有对应测试，修改这部分后必须跑 Go 测试。
- 密码仍按旧项目的明文方式存储，以保证旧数据库和 CLI 行为兼容；不要未经迁移直接改哈希方案。

### 品牌、页面入口与浏览器图标

- 登录页顶部使用紫色 `Z-UI`，登录按钮仍为“登录”，不要改动登录接口和提交逻辑。
- 桌面侧边栏及移动端抽屉侧边栏最上方均显示紫色 `Z-UI`，位于“系统状态”之上；它是不可点击的纯文本。
- 侧边栏原“其他”分组已移除，其中唯一的 GitHub 入口移至“面板设置”右上角。
- 面板所有页面共用 `web/html/common/head.html`，浏览器标签标题固定为小写 `z-ui`，不再随页面切换。
- 紫色 `z` 图标源文件为 `web/assets/z-ui-favicon.svg`；同时保留 ICO、32×32 PNG、180×180 Apple Touch PNG，兼容不同浏览器。
- `web/web.go` 提供 Safari 默认查找的标准入口：
  - `/favicon.ico`
  - `/favicon-32x32.png`
  - `/apple-touch-icon.png`
  - `/apple-touch-icon-precomposed.png`
- 图标入口使用禁止缓存响应头；普通静态资源仍使用长缓存。相关路由测试位于 `web/web_test.go`。
- Safari 会单独持久保存站点图标，普通刷新、清网页资源缓存、无痕窗口甚至重启 Safari 都可能继续显示旧图标。已验证全新站点来源会正确显示紫色 `z`；旧来源必须一次性移除 Safari 中该站点的网站数据/图标缓存才能刷新。不要把这误判为图标文件未生效。

### 两条独立更新链

z-ui 与 Xray 必须保持独立：

- z-ui 更新来源：`JamesZheng201141/z-ui` GitHub Releases。
- Xray 更新来源：`XTLS/Xray-core` GitHub Releases。
- 更新 z-ui 只替换 z-ui 可执行文件、`z-ui.service`、`/usr/bin/z-ui` 和 `/usr/local/z-ui/z-ui.sh`，不改 Xray 文件。
- 更新 Xray 只替换 `bin/xray-linux-<arch>`、`bin/geoip.dat`、`bin/geosite.dat`，不改 z-ui 程序。

网页系统状态页包含：

- “X-ray 版本”：显示 Xray 状态与版本，可切换官方 Xray 版本。
- “z-ui 更新”：检查并更新 z-ui 自己的 GitHub Release。

终端命令：

```bash
z-ui update   # 只更新 z-ui
z-ui xray     # 只切换 Xray 版本
z-ui          # 交互菜单；2 更新 z-ui，15 切换 X-ray 版本
```

后端入口：

- z-ui 更新：`web/service/panel.go`、`web/controller/server.go` 的 `/server/getZuiVersion` 和 `/server/updateZui/:version`。
- Xray 更新：`web/service/server.go`、`web/controller/server.go` 的 `/server/getXrayVersion` 和 `/server/installXray/:version`。
- 终端 Xray 文件安装 CLI：`z-ui xray-install --version <tag>`。

### 终端管理菜单

- `z-ui` 交互菜单按数字顺序展示 `0` 到 `15`，不要再把功能项插入其他编号之间。
- 功能编号保持兼容：`2` 更新 z-ui，`15` 独立切换 Xray 版本。
- 菜单末尾依次为 `14` 一键安装 bbr、`15` 切换 Xray 版本。

### 系统状态页布局

- PC 端（`md`，768px 及以上）保持原有布局：
  - 顶部四个仪表横向排列：CPU、内存、swap、硬盘。
  - X-ray 版本与 z-ui 更新并排、等高、等宽。
  - 运行时间与系统负载并排；实时速度与累计流量并排。
- 移动端（768px 以下）：
  - 顶部 CPU、内存、swap、硬盘四个仪表保持原样，不改其排列。
  - X-ray 版本、z-ui 更新、运行时间、系统负载、实时网络速度、累计网络流量六个卡片各占一整行。
- 移动端整行规则由 `<a-col :xs="24" :sm="24" :md="12">` 实现；顶部仪表不要随意改成整行，用户已明确要求保持原样。
- TCP/UDP 连接数卡片已按要求从页面移除，但后端采集字段仍保留。
- Vue 2 `<transition>` 只能有一个根元素。状态卡片整体已包在单个 `<div>` 中，后续不要把多行直接塞进同一个 `<transition>`。

## 3. 关键文件

- `main.go`：面板启动、setting 子命令、Xray 文件安装子命令。
- `z-ui.sh`：终端管理菜单、z-ui 自更新、Xray 独立更新。
- `install.sh`：首次安装或完整重装。
- `config/version`：面板内置版本号。
- `web/html/xui/index.html`：系统状态页、两个更新板块、布局和更新按钮。
- `web/html/login.html`：登录页紫色 `Z-UI` 品牌标题。
- `web/html/xui/common_sider.html`：桌面与移动端侧边栏品牌、导航项。
- `web/html/xui/setting.html`：账号设置、面板设置和 GitHub 入口。
- `web/html/common/head.html`：全站标签标题与 favicon 引用。
- `web/assets/z-ui-favicon.svg`、`z-ui-favicon.ico`、`z-ui-favicon-32x32.png`、`z-ui-favicon-180x180.png`：紫色 `z` 图标源文件和兼容格式。
- `web/web.go`：静态资源嵌入、Safari 标准图标路由和禁止缓存响应头。
- `web/web_test.go`：图标路由、Content-Type 和缓存响应头测试。
- `web/service/panel.go`：z-ui GitHub 版本检查与面板自更新。
- `web/service/server.go`：Xray GitHub 版本检查与文件更新。
- `web/service/user.go`、`web/controller/setting.go`：用户名密码修改。
- `.github/workflows/release.yml`：标签触发的 GitHub Actions 构建发布。

## 4. 测试方法

当前机器没有全局安装 Go；可使用临时工具链：

```bash
cd /Users/jameszheng/Desktop/ZHX/z-ui/z-ui
GOTOOLCHAIN=local GOPATH=/tmp/codex-z-ui-go.VtAfr5/gopath \
  /tmp/codex-z-ui-go.VtAfr5/go/bin/go test ./...
```

若临时 Go 已不存在，可下载 Go 1.22.12 macOS arm64 到 `/tmp` 后使用。

其他检查：

```bash
bash -n z-ui.sh
bash -n install.sh
git diff --check
xmllint --noout web/assets/z-ui-favicon.svg
node -e 'const fs=require("fs");const h=fs.readFileSync("web/html/xui/index.html","utf8");const s=[...h.matchAll(/<script>([\s\S]*?)<\/script>/g)];new Function(s.at(-1)[1]);console.log("index-js-ok")'
```

发布后应在服务器实际测试更新，并同时核对 z-ui 版本、Xray 版本、服务状态和页面显示。

## 5. 如何修改并发布到 GitHub

### 普通代码修改

```bash
cd /Users/jameszheng/Desktop/ZHX/z-ui/z-ui
# 修改并测试
git status
git add <files>
git commit -m "说明修改内容"
git push origin main
```

只修改 README/交接文档不需要重新发布安装包。修改嵌入前端或 Go 代码后，需要发布新版本才能在服务器更新。

### 正式发布新版本

1. 修改 `config/version`。
2. 同步修改 `README.md` 标题中的版本号。
3. 运行测试。
4. 提交并推送 `main`。
5. 创建并推送新的版本标签。
6. 等待两个架构和 Release 任务全部成功。
7. 在服务器网页检查更新并点击更新，确认版本、Xray 和页面布局。

```bash
git add -A
git commit -m "Release z-ui x.y.z"
git push origin main
git tag -a vx.y.z -m "z-ui x.y.z"
git push origin vx.y.z
```

推送 `v*` 标签后，GitHub Actions 自动：

- 在 Linux amd64 和 arm64 上编译静态二进制；
- 打包 `z-ui-linux-amd64.tar.gz` 和 `z-ui-linux-arm64.tar.gz`；
- 创建或更新对应 GitHub Release。

发布前核对：

- `config/version` 与标签版本一致，例如 `1.3.7` 对应 `v1.3.7`。
- `README.md` 标题为 `# z-ui x.y.z`。
- 本文件顶部的当前版本、Release、版本历史和正式标签列表同步更新。
- 不把 `HANDOFF.local.md`、服务器地址、账号密码、Cookie 或 token 提交到公开仓库。

查看进度：

```bash
gh run list --repo JamesZheng201141/z-ui
gh run watch <run-id> --repo JamesZheng201141/z-ui --exit-status
```

不要只改标签不改 `config/version`；正常发布必须让两者一致。

如果必须重新发布相同版本并强制移动已有标签，可以使用 `git push --force origin vX.Y.Z`。同版本重发后，面板网页可能因“当前版本=最新版本”不显示更新按钮，此时在服务器运行 `z-ui update` 强制更新。常规修改应升级版本号。

## 6. 本机 GitHub 授权方式

系统没有全局 `gh`。之前使用 `/tmp/codex-z-ui-gh.0XkLSo` 下的临时 GitHub CLI；`/tmp` 可能被系统清理。GitHub CLI 登录使用浏览器设备码，临时 token 在任务结束后已撤销，仓库中没有保存任何 token。

设备登录需要 `workflow` 权限，因为仓库包含 `.github/workflows/release.yml`：

```bash
GH_CONFIG_DIR=/tmp/codex-z-ui-gh.0XkLSo/config \
/tmp/codex-z-ui-gh.0XkLSo/gh_2.108.0_macOS_arm64/bin/gh auth login \
  --hostname github.com --git-protocol https --web --skip-ssh-key --scopes workflow
```

授权时选择 “Continue without it”，不要把 gh 永久设为全局 credential helper。随后在 Safari 中确认设备码并授权。

推送可使用临时凭据：

```bash
git -c credential.helper= \
  -c 'credential.helper=!GH_CONFIG_DIR=/tmp/codex-z-ui-gh.0XkLSo/config /tmp/codex-z-ui-gh.0XkLSo/gh_2.108.0_macOS_arm64/bin/gh auth git-credential' \
  push origin main
```

完成后撤销：

```bash
GH_CONFIG_DIR=/tmp/codex-z-ui-gh.0XkLSo/config \
/tmp/codex-z-ui-gh.0XkLSo/gh_2.108.0_macOS_arm64/bin/gh auth logout --hostname github.com
```

如果临时 `gh` 不存在，从 <https://github.com/cli/cli/releases> 下载 macOS arm64 包到 `/tmp`，不要写入仓库。

## 7. 当前版本历史

- `dd8d178`：导入并重命名基础项目。
- `5090633`：建立 GitHub 安装与 v1.0 发布流程。
- `9deee42`：修复用户名密码修改。
- `096be0b`：拆分 z-ui 与 Xray 更新。
- `a2d373f`：v1.0 卡片等高。
- `1cf24c1`：v1.1 下方统计卡片对齐。
- `795de82`：v1.2 修复多行 Vue transition 并最终对齐。
- `293be01`：v1.2.2 移除 TCP/UDP 卡片，保持两行对称。
- `e69919d`：v1.3，更新登录品牌与面板设置 GitHub 入口。
- `6ab1963`：v1.3.1，将紫色 Z-UI 品牌标识移至侧边栏顶部。
- `6cdebe7`：v1.3.3，统一浏览器标签页标题，并启用紫色 z 图标。
- `3f245ba`：v1.3.4，增加 ICO、PNG 和 Apple Touch 图标。
- `9d83c85`：v1.3.5，补齐 Safari 标准图标路径，并禁止图标入口被长期缓存。
- `e8035e9`：v1.3.6，修复移动端下方六个状态卡片排布；PC 布局和顶部四个仪表不变。
- `5aaf1e5`：v1.3.7，将终端管理菜单调整为按 `0` 到 `15` 的顺序展示。

正式标签当前为 `v1.0`、`v1.1`、`v1.2`、`v1.2.2`、`v1.3`、`v1.3.1`、`v1.3.3`、`v1.3.4`、`v1.3.5`、`v1.3.6`、`v1.3.7`。临时部署标签已清理。
