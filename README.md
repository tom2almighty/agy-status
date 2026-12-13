[English](README.en.md)

# agy-status

## 项目简介

基于 Antigravity CLI 原生 `statusLine` 接口的零依赖单二进制状态栏工具，提供 8 套主题配色（`cometix` / `catppuccin` / `tokyo-night` / `rose-pine` / `gruvbox` / `nord` / `dracula` / `mono`）、3 种外形（`plain` / `pill` / `powerline`）、4 种额度条样式（`cells` / `thin` / `ring` / `none`）与自适应换行布局（`auto` / `single` / `two-line`），直观显示模型及思考强度、上下文窗口、Token 与累计缓存命中率、CLI 原生花费统计及 Gemini 5h/7d 额度。

## 开发环境配置

- 依赖要求：Go 1.24 或更高版本（仅使用标准库，无外部依赖、无网络请求、无环境变量要求）。
- 本地测试与预览：

```powershell
go test ./...
go run . preview
go run . preview --theme all
go run . preview --shape all
go run . preview --bar all
go run . preview --layout all
```

## 构建与部署

构建可执行文件：

```powershell
go build -o agy-status.exe .
```

一键安装或卸载（自动写入或清理 `~/.gemini/antigravity-cli/settings.json` 中的 `statusLine` 配置）：

```powershell
# 替换默认状态栏（可附带初始主题/外形/额度条/布局，写入 agy-status.json）
.\agy-status.exe install
.\agy-status.exe install --theme cometix --shape powerline --bar cells

# 叠加在默认状态栏下方（隐藏重复的模型名称）
.\agy-status.exe install --stack

# 终端未安装 Nerd Fonts 时使用纯字符回退模式
.\agy-status.exe install --ascii

# 卸载并恢复默认状态栏
.\agy-status.exe uninstall
```

随时切换外观或显示项（写入 `~/.gemini/antigravity-cli/agy-status.json`，下一次刷新立即生效，无需重启 CLI）：

```powershell
# 查看当前配置与可选项
agy-status config

# 切换配色、外形、额度条、布局或花费开关
agy-status config --theme tokyo-night --shape pill --bar thin
agy-status config --layout two-line
agy-status config --no-cost
agy-status config --reset
```

也可以在 Antigravity CLI TUI 中手动绑定或移除：

```text
/statusline ~/.gemini/antigravity-cli/bin/agy-status.exe
/statusline delete
```

## 开源许可证

本项目采用 AGPL-3.0 开源许可证。主题配色与外形布局参考自 [ncdeng/agy-zh-pack](https://github.com/ncdeng/agy-zh-pack)（MIT License）。
