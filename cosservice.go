package main

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"cosp-desktop/internal/cosstore"
	"github.com/wailsapp/wails/v3/pkg/application"
	"golang.design/x/clipboard"
)

type COSService struct {
	config          cosstore.ConfigStore
	window          application.Window
	clipboardUpload sync.Mutex
}

type ClipboardUploadResult struct {
	Object cosstore.Object `json:"object"`
	Copied bool            `json:"copied"`
}

var clipboardPNG = clipboard.Register("image/png")

func (s *COSService) Settings() (cosstore.Settings, error) {
	return s.config.Settings()
}

func (s *COSService) SaveSettings(credentials cosstore.Credentials) (cosstore.Settings, error) {
	return s.config.Save(credentials)
}

func (s *COSService) List(ctx context.Context, prefix string) ([]cosstore.Object, error) {
	bucket, err := s.config.Bucket()
	if err != nil {
		return nil, err
	}
	return bucket.List(ctx, prefix)
}

func (s *COSService) UploadFile(ctx context.Context) (*cosstore.Object, error) {
	bucket, err := s.config.Bucket()
	if err != nil {
		return nil, err
	}
	path, err := application.Get().Dialog.OpenFile().
		AttachToWindow(s.window).
		SetTitle("选择要上传的图片").
		AddFilter("图片文件", "*.png;*.jpg;*.jpeg;*.webp;*.gif;*.bmp;*.tif;*.tiff;*.svg;*.avif;*.ico;*.heic;*.heif;*.jp2;*.psd").
		AddFilter("所有文件", "*.*").
		PromptForSingleSelection()
	if err != nil {
		// Wails v3.0.0's Windows picker uses an internal cancellation error.
		if err.Error() == "cancelled by user" {
			return nil, nil
		}
		return nil, fmt.Errorf("选择图片: %w", err)
	}
	if path == "" {
		return nil, nil // The picker was dismissed.
	}
	object, err := bucket.UploadFile(ctx, path)
	return &object, err
}

func (s *COSService) UploadClipboard(ctx context.Context) (ClipboardUploadResult, error) {
	if !s.clipboardUpload.TryLock() {
		return ClipboardUploadResult{}, errors.New("已有剪贴板图片正在上传")
	}
	defer s.clipboardUpload.Unlock()

	bucket, err := s.config.Bucket()
	if err != nil {
		return ClipboardUploadResult{}, err
	}
	data, err := clipboardImage(ctx)
	if err != nil {
		return ClipboardUploadResult{}, err
	}
	object, err := bucket.UploadBytes(ctx, data)
	if err != nil {
		return ClipboardUploadResult{}, err
	}

	copyContext, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	_, err = clipboard.Write(copyContext, clipboard.FmtText, []byte(object.URL))
	if err != nil {
		// The COS object already exists. Return it so the caller can offer manual copying.
		log.Printf("复制上传链接到剪贴板: %v", err)
	}
	return ClipboardUploadResult{Object: object, Copied: err == nil}, nil
}

func (s *COSService) Delete(ctx context.Context, key string) error {
	bucket, err := s.config.Bucket()
	if err != nil {
		return err
	}
	return bucket.Delete(ctx, key)
}

func clipboardImage(ctx context.Context) ([]byte, error) {
	if err := clipboard.Init(); err != nil {
		return nil, fmt.Errorf("初始化系统剪贴板: %w", err)
	}
	ctx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()
	if data, err := clipboard.Read(ctx, clipboardPNG); err == nil && len(data) > 0 {
		return data, nil
	}
	data, imageErr := clipboard.Read(ctx, clipboard.FmtImage)
	if imageErr == nil && len(data) > 0 {
		return data, nil
	}
	text, textErr := clipboard.Read(ctx, clipboard.FmtText)
	if textErr != nil && !errors.Is(textErr, clipboard.ErrNoData) {
		return nil, fmt.Errorf("读取系统剪贴板: %w", textErr)
	}
	if len(text) == 0 {
		if imageErr != nil && !errors.Is(imageErr, clipboard.ErrNoData) {
			return nil, fmt.Errorf("读取剪贴板图片: %w", imageErr)
		}
		return nil, errors.New("剪贴板中没有图片")
	}

	value := strings.TrimSpace(string(text))
	base64Text := value
	if metadata, payload, ok := strings.Cut(value, ","); ok &&
		strings.HasPrefix(metadata, "data:image/") && strings.HasSuffix(metadata, ";base64") {
		base64Text = payload
	}
	if decoded, err := base64.StdEncoding.DecodeString(base64Text); err == nil {
		return decoded, nil
	}
	return []byte(value), nil // COS image detection checks for SVG text.
}

func (s *COSService) previewMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/cos-preview" {
			next.ServeHTTP(w, r)
			return
		}
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		key := r.URL.Query().Get("key")
		if r.Method != http.MethodGet || key == "" || key == "/" {
			http.Error(w, "缺少有效的 COS 对象键", http.StatusBadRequest)
			return
		}
		bucket, err := s.config.Bucket()
		if err != nil {
			http.Error(w, err.Error(), http.StatusServiceUnavailable)
			return
		}
		ctx, cancel := context.WithTimeout(r.Context(), 45*time.Second)
		defer cancel()
		data, mime, err := bucket.Preview(ctx, key)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadGateway)
			return
		}
		w.Header().Set("Content-Type", mime)
		// If the WebView cancels the preview, there is no response left to write.
		w.Write(data)
	})
}
