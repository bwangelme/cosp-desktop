# COSP Desktop

**English** · [简体中文](README.zh-CN.md)

COSP Desktop is a Windows client for uploading, browsing, and deleting images in Tencent Cloud Object Storage (COS). It is built with Go, Wails v3, and Vue.

## Download

Choose the executable for your PC from [GitHub Releases](https://github.com/bwangelme/cosp-desktop/releases). Use `cosp-desktop.exe` on x64 Intel or AMD PCs and `cosp-desktop-arm64.exe` on Windows on Arm.

## Features

- **Upload images** by selecting a local file or pressing `Ctrl+V` to upload a screenshot from the clipboard. Clipboard upload also accepts Base64-encoded image text and SVG text.
- **Upload from the system tray** by right-clicking the app icon in the Windows notification area and choosing **Paste and upload** (粘贴上传). A successful upload copies the image URL and shows a notification. The tray stays available when you close the main window. Choose **Quit** (退出) from the tray menu to exit.
- **Find objects** by pressing `Alt+F` to focus the object-key prefix search. The list shows 50 objects per page, with the most recently modified objects first.
- **Preview images** by selecting an object, including images in private buckets you can access. Click the preview to enlarge it and switch between **Fit to window** (适应窗口) and **Actual size** (原始尺寸). Press `Esc` to close the enlarged preview.
- **Delete objects** by selecting an object or entering its full key, such as `images/photo.png`, and confirming the deletion. For versioned buckets, COS applies its versioning rules.

Uploads go to the bucket root and use the same second-resolution naming format as cosp, such as `2026-12-12-153000.png`. Previews support PNG, JPEG, WebP, GIF, BMP, ICO, AVIF, SVG, and common TIFF variants, with a source file size limit of 32 MiB. Copied object links follow the bucket's access permissions.

## Configure Tencent Cloud COS

Run the executable on Windows. The app requires the [Microsoft Edge WebView2 Evergreen Runtime](https://developer.microsoft.com/microsoft-edge/webview2/#download-section).

On first use, open **Connection settings** (连接设置) and enter the full bucket name (for example, `images-1250000000`), region (for example, `ap-singapore`), SecretId, and SecretKey. Listing, previewing, uploading, and deleting objects require `cos:GetBucket`, `cos:GetObject`, `cos:PutObject`, and `cos:DeleteObject` permissions, respectively.

The app can read `bucket`, `region`, `secret_id`, and `secret_key` from the `[common]` section of an existing cosp configuration at `%USERPROFILE%\.cos.conf`. Settings saved in the app take precedence and are stored in `%APPDATA%\cosp-desktop\config.json`. Windows DPAPI encrypts the SecretKey for the current user. Both architectures use `%APPDATA%\cosp-desktop.exe` for WebView2 data.

## Build from source

You need Go 1.26 or later, Node.js 22.12 or a newer LTS version, npm, and the Wails v3 CLI.

Run these commands from the repository root to build for Windows x64.

```sh
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0
wails3 build GOOS=windows GOARCH=amd64
```

Set `GOARCH` to `arm64` to build for Windows ARM64. Both builds write to `bin/cosp-desktop.exe`. Rename the first executable before starting the second build if you want to keep both.

On Windows, run `wails3 dev` to start the app in development mode. Run `go test ./...` to test uploads, pagination, previews, and deletion against a local mock COS service.

## Remove the app

Quit from the system tray, then delete the downloaded executable. To remove local settings and WebView2 data, delete the two AppData locations listed above after the app exits.

## Code signing policy

The project has applied for open-source code signing from SignPath Foundation. See the [code signing policy](CODE_SIGNING.md) for release roles, signing status, and data handling.

## License

The project is licensed under the [MIT License](LICENSE).
