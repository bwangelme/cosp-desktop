# 代码签名政策（Code signing policy）

本项目正在申请 SignPath Foundation 的开源代码签名。当前发行版的签名状态以 [GitHub Releases](https://github.com/bwangelme/cosp-desktop/releases) 中的发行说明为准。

获批后，使用该服务签名的发行版将注明以下署名。

> Free code signing provided by [SignPath.io](https://about.signpath.io/), certificate by [SignPath Foundation](https://signpath.org/).

## 发布与审批

仓库维护者 [bwangelme](https://github.com/bwangelme) 负责提交、审查和批准正式发布的签名请求。外部贡献由维护者审查。用于签名的 Windows x64 和 ARM64 程序由 GitHub 托管运行器从对应的公开源码构建，每次签名须由发布批准者确认。

## 隐私

应用连接用户配置的腾讯云 COS 存储桶以执行列出、预览、上传和删除操作。应用在用户触发粘贴上传时读取剪贴板中的图片，并在上传成功后写回图片链接。通过界面配置的 COS 凭证保存在本机，Windows 使用当前用户的 DPAPI 加密 SecretKey。

COS 请求及存储的图片由用户选择的腾讯云服务处理。应用用 Microsoft Edge WebView2 渲染界面。 [腾讯云隐私声明](https://www.tencentcloud.com/document/product/301/17345) · [Microsoft 隐私声明](https://privacy.microsoft.com/privacystatement)
