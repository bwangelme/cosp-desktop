package main

import (
	"context"
	"log"
	"runtime"

	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

const trayUploadedEvent = "cosp:tray-uploaded"

type trayNotifier struct {
	native *notifications.NotificationService
}

func (n *trayNotifier) ServiceStartup(ctx context.Context, options application.ServiceOptions) error {
	if runtime.GOOS != "windows" {
		return nil
	}
	service := notifications.New()
	if err := service.ServiceStartup(ctx, options); err != nil {
		log.Printf("初始化系统通知: %v", err)
		return nil
	}
	n.native = service
	return nil
}

func (n *trayNotifier) ServiceShutdown() error {
	if n.native != nil {
		return n.native.ServiceShutdown()
	}
	return nil
}

func (n *trayNotifier) show(app *application.App, id, title, body string) {
	if app.Context().Err() != nil {
		return
	}
	if n.native != nil {
		err := application.InvokeSyncWithError(func() error {
			return n.native.SendNotification(notifications.NotificationOptions{
				ID: id, Title: title, Body: body,
				Sound: &notifications.NotificationSound{Silent: true},
			})
		})
		if err == nil {
			return
		}
		log.Printf("显示系统通知: %v", err)
	}
	app.Dialog.Info().SetTitle(title).SetMessage(body).Show()
}

func setupTray(app *application.App, service *COSService, notifier *trayNotifier) {
	service.window.RegisterHook(events.Common.WindowClosing, func(event *application.WindowEvent) {
		if app.Context().Err() != nil {
			return
		}
		event.Cancel()
		application.InvokeSync(func() { service.window.Hide() })
	})

	open := func() { showMainWindow(service.window) }
	menu := app.NewMenu()
	menu.Add("粘贴上传").OnClick(func(*application.Context) {
		// Wails runs menu callbacks off the UI thread. The app context cancels an
		// in-flight upload if the user quits from the menu.
		result, err := service.UploadClipboard(app.Context())
		if app.Context().Err() != nil {
			return
		}
		if err != nil {
			notifier.show(app, "cosp-paste-error", "粘贴上传失败", err.Error())
			return
		}
		app.Event.Emit(trayUploadedEvent)
		if result.Copied {
			notifier.show(app, result.Object.Key, "图片已上传", "图片 URL 已复制到剪贴板。")
			return
		}
		notifier.show(app, result.Object.Key, "图片已上传", "复制链接失败。请在主窗口选择图片并复制链接。")
	})
	menu.Add("打开主窗口").OnClick(func(*application.Context) { open() })
	menu.AddSeparator()
	menu.Add("退出").OnClick(func(*application.Context) { app.Quit() })

	tray := app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip("COS 图片管理器")
	tray.SetMenu(menu)
	tray.OnClick(open)
}

func showMainWindow(window application.Window) {
	if window.NativeWindow() == nil || application.Get().Context().Err() != nil {
		return
	}
	application.InvokeSync(func() {
		window.Show()
		if window.IsMinimised() {
			window.UnMinimise()
		}
		window.Focus()
	})
}
