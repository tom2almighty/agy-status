[English](README.en.md)

# agy-status

## 项目简介

基于 Antigravity CLI 原生 `statusLine` 接口的单二进制状态栏工具，采用 Catppuccin Mocha 配色、Nerd Fonts 图标、会话累计缓存命中率进度条与分段 Gemini 额度条（5h 5 格 / 7d 7 格）显示模型及思考强度、上下文窗口与 Token 用量。

## 开发环境配置

- 依赖要求：Go 1.24 或更高版本（仅使用标准库，无外部依赖、无环境变量要求）。
- 本地测试与预览：

```powershell
go test ./...
go run . preview
```

## 构建与部署

构建可执行文件：

```powershell
go build -o agy-status.exe .
```

一键安装或卸载（自动写入或清理 `~/.gemini/antigravity-cli/settings.json` 中的 `statusLine` 配置）：

```powershell
# 替换默认状态栏
.\agy-status.exe install

# 叠加在默认状态栏下方（隐藏重复的模型名称）
.\agy-status.exe install --stack

# 终端未安装 Nerd Fonts 时使用纯字符回退模式
.\agy-status.exe install --ascii

# 卸载并恢复默认状态栏
.\agy-status.exe uninstall
```

也可以在 Antigravity CLI TUI 中手动绑定或移除：

```text
/statusline ~/.gemini/antigravity-cli/bin/agy-status.exe
/statusline delete
```

## 开源许可证

本项目采用 AGPL-3.0 开源许可证。
