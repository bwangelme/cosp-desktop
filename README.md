# COS 图片管理器

**简体中文** · [English](README.en.md)

这是一个用 Go、Wails v3 和 Vue 编写的 Windows 桌面客户端，用于上传、浏览和删除腾讯云对象存储（COS）中的图片。

## 下载

在 [GitHub 发行版](https://github.com/bwangelme/cosp-desktop/releases) 中选择适合电脑架构的 `.exe`。普通 Intel 和 AMD 电脑使用 x64 版，Windows on Arm 电脑使用 ARM64 版。

## 功能

- **上传图片** 从本地选择图片，或按 `Ctrl+V` 上传剪贴板里的截图。也支持粘贴图片 Base64 文本和 SVG 文本。
- **托盘快捷上传** 右键 Windows 通知区域的应用图标，选择「粘贴上传」。上传成功后会复制图片链接并显示提示。关闭主窗口后，仍可从托盘上传，也可以选择「退出」关闭应用。
- **查找图片** 按 `Alt+F` 聚焦对象键前缀搜索框。列表按最后修改时间从新到旧排列，每页显示 50 个对象。
- **预览图片** 选中对象即可预览，包括有权限访问的私有桶图片。点击预览图可放大，并在「适应窗口」和「原始尺寸」之间切换。按 `Esc` 关闭大图。
- **删除对象** 选择列表中的对象，或输入完整对象键，例如 `images/photo.png`，确认后删除。已开启版本控制的存储桶按 COS 的版本规则处理。

上传对象存放在桶的根目录，名称沿用 cosp 的秒级格式，例如 `2026-12-12-153000.png`。预览支持 PNG、JPEG、WebP、GIF、BMP、ICO、AVIF、SVG 和常见 TIFF，原文件大小上限为 32 MiB。复制的对象链接遵循存储桶原有的访问权限。

## 配置腾讯云 COS

在 Windows 上打开构建后的 `bin/cosp-desktop.exe`。应用依赖 [Microsoft Edge WebView2 Evergreen Runtime](https://developer.microsoft.com/microsoft-edge/webview2/#download-section)。

首次使用时，打开「连接设置」并填写完整的 Bucket 名称（例如 `images-1250000000`）、Region（例如 `ap-singapore`）、SecretId 和 SecretKey。列出、预览、上传和删除分别需要目标桶的 `cos:GetBucket`、`cos:GetObject`、`cos:PutObject` 和 `cos:DeleteObject` 权限。

程序兼容已有的 cosp 配置，读取 `%USERPROFILE%\.cos.conf` 的 `[common]` 节中的 `bucket`、`region`、`secret_id` 和 `secret_key`。通过界面保存的配置优先，位于 `%APPDATA%\cosp-desktop\config.json`。Windows 使用当前用户的 DPAPI 加密其中的 SecretKey。WebView2 数据位于 `%APPDATA%\cosp-desktop.exe`，两个架构共用该目录。

## 从源码构建

需要 Go 1.26 或更新版本、Node.js 22.12 或更新的 LTS 版本、npm，以及 Wails v3 CLI。

在仓库根目录运行以下命令即可构建 Windows x64 版本。

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
wails3 build GOOS=windows GOARCH=amd64
```

将 `GOARCH` 改为 `arm64` 可构建 Windows ARM64 版本。两种构建都输出到 `bin/cosp-desktop.exe`，如需同时保留两个版本，请在第二次构建前重命名第一个产物。

在 Windows 上可用 `wails3 dev` 启动调试。运行 `go test ./...` 可以使用本地模拟 COS 验证上传、分页、预览和删除流程。

## 移除程序

从托盘菜单退出后，删除下载的 `.exe`。如需清理本地配置和 WebView2 数据，可在退出后处理上面的两个 AppData 目录。

## 代码签名政策（Code signing policy）

项目正在申请 SignPath Foundation 的开源代码签名。发布角色、签名状态和数据处理方式见 [代码签名政策](CODE_SIGNING.md)。

## 开源许可证

本项目采用 [MIT 许可证](LICENSE)。
