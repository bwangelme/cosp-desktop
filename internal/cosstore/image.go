package cosstore

import (
	"bytes"
	"context"
	"encoding/xml"
	"errors"
	"fmt"
	"image/png"
	"io"

	"github.com/h2non/filetype"
	"golang.org/x/image/tiff"
)

const maxPreviewSize = 32 << 20

type imageFormat struct {
	ext  string
	mime string
}

func detectImage(data []byte) (imageFormat, error) {
	if len(data) >= 12 && string(data[4:8]) == "ftyp" &&
		(string(data[8:12]) == "avif" || string(data[8:12]) == "avis") {
		return imageFormat{"avif", "image/avif"}, nil
	}
	kind, err := filetype.Image(data)
	if err == nil && kind != filetype.Unknown {
		return imageFormat{kind.Extension, kind.MIME.Value}, nil
	}

	// Accept XML files whose first element is SVG, including clipboard SVG text.
	data = bytes.TrimPrefix(data, []byte{0xef, 0xbb, 0xbf})
	decoder := xml.NewDecoder(bytes.NewReader(data))
	for {
		token, err := decoder.Token()
		if err != nil {
			break
		}
		if element, ok := token.(xml.StartElement); ok {
			if element.Name.Local == "svg" &&
				(element.Name.Space == "" || element.Name.Space == "http://www.w3.org/2000/svg") {
				return imageFormat{"svg", "image/svg+xml"}, nil
			}
			break
		}
	}
	return imageFormat{}, errors.New("请选择支持的图片格式，例如 PNG、JPEG、WebP、GIF、BMP、TIFF 或 SVG")
}

func (b Bucket) Preview(ctx context.Context, key string) ([]byte, string, error) {
	response, err := b.client.Object.Get(ctx, key, nil)
	if err != nil {
		return nil, "", fmt.Errorf("读取 COS 图片: %w", err)
	}
	defer response.Body.Close() // GET response body is read-only.
	if response.ContentLength > maxPreviewSize {
		return nil, "", errors.New("图片超过 32 MiB 预览上限")
	}
	data, err := io.ReadAll(io.LimitReader(response.Body, maxPreviewSize+1))
	if err != nil {
		return nil, "", fmt.Errorf("下载预览: %w", err)
	}
	if len(data) > maxPreviewSize {
		return nil, "", errors.New("图片超过 32 MiB 预览上限")
	}

	format, err := detectImage(data[:min(4096, len(data))])
	if err != nil {
		return nil, "", errors.New("此对象无法作为图片预览")
	}
	switch format.ext {
	case "png", "jpg", "gif", "webp", "bmp", "ico", "avif", "svg":
		return data, format.mime, nil
	case "tif":
		preview, err := tiffPreview(data)
		return preview, "image/png", err
	default:
		return nil, "", errors.New("此图片格式暂不支持预览")
	}
}

func tiffPreview(data []byte) ([]byte, error) {
	info, err := tiff.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("读取 TIFF 图片信息: %w", err)
	}
	const maxPixels = 25_000_000
	if info.Width <= 0 || info.Height <= 0 || info.Width > maxPixels/info.Height {
		return nil, errors.New("TIFF 图片尺寸超过预览上限")
	}
	picture, err := tiff.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("解码 TIFF 图片: %w", err)
	}
	var preview bytes.Buffer
	if err := png.Encode(&preview, picture); err != nil {
		return nil, fmt.Errorf("转换 TIFF 预览: %w", err)
	}
	return preview.Bytes(), nil
}
