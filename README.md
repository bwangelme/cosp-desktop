# COS 图片管理器

使用 Go、Wails v3 和 Vue 构建的腾讯云 COS Windows 桌面客户端。

## 使用

在 Windows 上打开 `bin/cosp-desktop.exe`。应用依赖 [Microsoft Edge WebView2 Evergreen Runtime](https://developer.microsoft.com/microsoft-edge/webview2/#download-section)。

首次使用时，在「连接设置」中填写完整 Bucket 名称（例如 `images-1250000000`）、Region（例如 `ap-singapore`）、SecretId 和 SecretKey。密钥需要对应存储桶的 `cos:GetBucket`、`cos:GetObject`、`cos:PutObject` 和 `cos:DeleteObject` 权限。

已有 cosp 配置时，应用会自动读取 `%USERPROFILE%\.cos.conf` 的 `[common]` 节，识别 `bucket`、`region`、`secret_id` 和 `secret_key`。从界面保存的配置位于 `%APPDATA%\cosp-desktop\config.json`，优先用于后续连接。Windows 使用当前用户的 DPAPI 保护界面保存的 SecretKey。

- **上传图片** 打开系统选图窗口，将选中的文件上传至存储桶根目录。对象名为时间戳、随机后缀和图片扩展名。
- **粘贴上传** 直接读取剪贴板中的图片，支持截图、图片 Base64 文本和 SVG 文本。可在主界面按 `Ctrl+V`，或右键 Windows 右下角通知区域的图标，选择「粘贴上传」。上传成功后自动复制图片 URL 并显示提示。关闭主窗口后托盘继续运行，可在托盘菜单中打开主窗口或退出应用。
- **列出和预览** 支持按对象键前缀查找，按最后修改时间从新到旧排列，每页 50 个对象。选中图片后，应用通过签名请求预览私有桶图片。预览支持 PNG、JPEG、WebP、GIF、BMP、ICO、AVIF、SVG 和常见 TIFF，原文件大小上限为 32 MiB。复制的对象链接遵循存储桶原有访问权限。
- **删除** 选择列表中的对象，或在删除对话框输入完整对象键（例如 `images/photo.png`），然后确认。应用调用 COS 的 `DeleteObject`，已开启版本控制的存储桶按 COS 的版本规则处理。

## 构建

需要 Go 1.26 或更新版、Node.js 22.12 或更新的 LTS 版本，以及 Wails v3 CLI。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
wails3 build GOOS=windows GOARCH=amd64
```

构建产物为 `bin/cosp-desktop.exe`。将 `GOARCH` 改为 `arm64` 可构建 Windows ARM64 版。在 Windows 上可运行 `wails3 dev` 调试。

`go test ./...` 会在本机启动模拟 COS，验证对象操作及 cosp 配置兼容性。
