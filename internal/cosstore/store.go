package cosstore

import (
	"bytes"
	"cmp"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"slices"
	"time"

	"github.com/tencentyun/cos-go-sdk-v5"
)

const cosListLimit = 1000

type Object struct {
	Key          string `json:"key"`
	Size         int64  `json:"size"`
	LastModified string `json:"lastModified"`
	URL          string `json:"url"`
	modifiedAt   time.Time
}

type Bucket struct {
	client *cos.Client
}

func (s ConfigStore) Bucket() (Bucket, error) {
	credentials, _, err := s.load()
	if err != nil {
		return Bucket{}, err
	}
	endpoint := &url.URL{
		Scheme: "https",
		Host:   credentials.Bucket + ".cos." + credentials.Region + ".myqcloud.com",
	}
	return newBucket(endpoint, credentials), nil
}

func newBucket(endpoint *url.URL, credentials Credentials) Bucket {
	client := cos.NewClient(&cos.BaseURL{BucketURL: endpoint}, &http.Client{
		Transport: &cos.AuthorizationTransport{
			SecretID:  credentials.SecretID,
			SecretKey: credentials.SecretKey,
		},
		Timeout: 2 * time.Minute,
		CheckRedirect: func(_ *http.Request, _ []*http.Request) error {
			return http.ErrUseLastResponse
		},
	})
	return Bucket{client: client}
}

func (b Bucket) List(ctx context.Context, prefix string) ([]Object, error) {
	options := &cos.BucketGetOptions{Prefix: prefix, MaxKeys: cosListLimit, EncodingType: "url"}
	objects := make([]Object, 0)
	// COS paginates by object key, so the full prefix must be read before sorting by time.
	for {
		result, _, err := b.client.Bucket.Get(ctx, options)
		if err != nil {
			return nil, fmt.Errorf("读取 COS 对象列表: %w", err)
		}
		for _, entry := range result.Contents {
			key, err := decodeKey(entry.Key, result.EncodingType)
			if err != nil {
				return nil, err
			}
			objects = append(objects, b.newObject(key, entry.Size, entry.LastModified))
		}
		if !result.IsTruncated {
			break
		}

		next, err := decodeKey(result.NextMarker, result.EncodingType)
		if err != nil {
			return nil, err
		}
		if next == "" && len(result.Contents) > 0 {
			next = objects[len(objects)-1].Key
		}
		if next <= options.Marker {
			return nil, errors.New("COS 未返回有效的分页位置")
		}
		options.Marker = next
	}

	slices.SortFunc(objects, func(a, b Object) int {
		if order := b.modifiedAt.Compare(a.modifiedAt); order != 0 {
			return order
		}
		return cmp.Compare(a.Key, b.Key)
	})
	return objects, nil
}

func decodeKey(key, encoding string) (string, error) {
	if encoding != "url" {
		return key, nil
	}
	decoded, err := url.PathUnescape(key)
	if err != nil {
		return "", fmt.Errorf("解析 COS 对象键: %w", err)
	}
	return decoded, nil
}

func (b Bucket) newObject(key string, size int64, modified string) Object {
	// Set Path directly so object keys retain their original slash and dot segments.
	address := *b.client.BaseURL.BucketURL
	address.Path = "/" + key
	modifiedAt, err := time.Parse(time.RFC3339, modified)
	if err != nil {
		// Retain the original metadata and sort objects with unknown dates last.
		modifiedAt = time.Time{}
	}
	return Object{Key: key, Size: size, LastModified: modified, URL: address.String(), modifiedAt: modifiedAt}
}

func (b Bucket) UploadFile(ctx context.Context, path string) (Object, error) {
	file, err := os.Open(path)
	if err != nil {
		return Object{}, fmt.Errorf("打开图片: %w", err)
	}
	defer file.Close() // The file is read-only.

	info, err := file.Stat()
	if err != nil {
		return Object{}, fmt.Errorf("读取图片信息: %w", err)
	}
	if !info.Mode().IsRegular() {
		return Object{}, errors.New("请选择一个本地图片文件")
	}
	header, err := io.ReadAll(io.LimitReader(file, 4096))
	if err != nil {
		return Object{}, fmt.Errorf("读取图片头: %w", err)
	}
	format, err := detectImage(header)
	if err != nil {
		return Object{}, err
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return Object{}, fmt.Errorf("重置图片读取位置: %w", err)
	}
	return b.put(ctx, file, info.Size(), format)
}

func (b Bucket) UploadBytes(ctx context.Context, data []byte) (Object, error) {
	format, err := detectImage(data)
	if err != nil {
		return Object{}, err
	}
	return b.put(ctx, bytes.NewReader(data), int64(len(data)), format)
}

func (b Bucket) put(ctx context.Context, data io.Reader, size int64, format imageFormat) (Object, error) {
	now := time.Now()
	var nonce [6]byte
	rand.Read(nonce[:]) // crypto/rand.Read always fills the buffer.
	key := now.Format("2006-01-02-150405") + "-" + hex.EncodeToString(nonce[:]) + "." + format.ext
	flags := http.Header{"X-Cos-Forbid-Overwrite": {"true"}}
	_, err := b.client.Object.Put(ctx, key, data, &cos.ObjectPutOptions{
		ObjectPutHeaderOptions: &cos.ObjectPutHeaderOptions{
			ContentType: format.mime, ContentLength: size, XOptionHeader: &flags,
		},
	})
	if err != nil {
		return Object{}, fmt.Errorf("上传图片到 COS: %w", err)
	}
	return b.newObject(key, size, now.Format(time.RFC3339)), nil
}

func (b Bucket) Delete(ctx context.Context, key string) error {
	if key == "" || key == "/" {
		return errors.New("请输入完整的 COS 对象键")
	}
	// DeleteObject also succeeds when the exact key is absent.
	if _, err := b.client.Object.Delete(ctx, key); err != nil {
		return fmt.Errorf("删除 COS 对象: %w", err)
	}
	return nil
}
