package main

import (
	"embed"
	"log"

	"cosp-desktop/internal/cosstore"
	"github.com/wailsapp/wails/v3/pkg/application"
)

//go:embed all:frontend/dist
var assets embed.FS

//go:embed build/appicon.png
var icon []byte

const mainWindowName = "cosp-main"

func main() {
	config, err := cosstore.NewConfigStore()
	if err != nil {
		log.Fatal(err)
	}
	service := &COSService{config: config}
	toasts := &trayNotifier{}
	app := application.New(application.Options{
		Name:        "com.cosp.desktop",
		Description: "上传、预览和管理腾讯云 COS 图片",
		Icon:        icon,
		Services: []application.Service{
			application.NewService(service),
			application.NewService(toasts),
		},
		Assets: application.AssetOptions{
			Handler:    application.AssetFileServerFS(assets),
			Middleware: service.previewMiddleware,
		},
		SingleInstance: &application.SingleInstanceOptions{
			UniqueID: "com.cosp.desktop",
			OnSecondInstanceLaunch: func(application.SecondInstanceData) {
				if window, ok := application.Get().Window.GetByName(mainWindowName); ok {
					showMainWindow(window)
				}
			},
		},
	})
	service.window = app.Window.NewWithOptions(application.WebviewWindowOptions{
		Name:             mainWindowName,
		Title:            "COS 图片管理器",
		Width:            1180,
		Height:           760,
		MinWidth:         840,
		MinHeight:        580,
		BackgroundColour: application.NewRGB(247, 248, 252),
		URL:              "/",
	})
	setupTray(app, service, toasts)
	if err := app.Run(); err != nil {
		log.Fatal(err)
	}
}
