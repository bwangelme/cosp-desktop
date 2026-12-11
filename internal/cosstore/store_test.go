package cosstore

import (
	"bytes"
	"fmt"
	"hash/crc64"
	"image"
	"image/png"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestCOSObjectOperations(t *testing.T) {
	const (
		oldestKey = "folder/a.png"
		key       = "folder/中文 +%#.png"
		newestKey = "folder/🌄.png"
	)
	var imageFile bytes.Buffer
	if err := png.Encode(&imageFile, image.NewRGBA(image.Rect(0, 0, 3, 2))); err != nil {
		t.Fatal(err)
	}
	data := imageFile.Bytes()
	requests := make(chan string, 8)
	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !strings.Contains(r.Header.Get("Authorization"), "q-ak=test-id") {
			t.Error("request was not signed with the test credentials")
		}
		switch {
		case r.Method == http.MethodGet && r.URL.Path == "/":
			query := r.URL.Query()
			if query.Get("prefix") != "folder/" || query.Get("encoding-type") != "url" || query.Get("max-keys") != "1000" {
				t.Errorf("unexpected list query: %s", r.URL.RawQuery)
			}
			marker := query.Get("marker")
			if marker != "" && marker != key {
				t.Errorf("unexpected marker: %q", marker)
			}
			requests <- "list"
			writeEntry := func(objectKey, modified string) {
				fmt.Fprintf(w, `<Contents><Key>%s</Key><Size>%d</Size><LastModified>%s</LastModified></Contents>`,
					url.PathEscape(objectKey), len(data), modified)
			}
			fmt.Fprintf(w, `<ListBucketResult><EncodingType>url</EncodingType><IsTruncated>%t</IsTruncated>`, marker == "")
			if marker == "" {
				fmt.Fprintf(w, `<NextMarker>%s</NextMarker>`, url.PathEscape(key))
				writeEntry(oldestKey, "2026-12-11T08:00:00+09:00")
				writeEntry(key, "2026-12-11T00:00:00Z")
			} else {
				writeEntry(newestKey, "2026-12-11T00:00:00.001Z")
			}
			fmt.Fprint(w, "</ListBucketResult>")
		case r.Method == http.MethodGet && r.URL.Path == "/"+key:
			requests <- "preview"
			w.Header().Set("Content-Type", "application/octet-stream")
			w.Write(data)
		case r.Method == http.MethodPut && strings.HasSuffix(r.URL.Path, ".png"):
			requests <- "upload"
			keyTimestamp := strings.TrimSuffix(strings.TrimPrefix(r.URL.Path, "/"), ".png")
			if _, err := time.Parse("2006-01-02-150405", keyTimestamp); err != nil {
				t.Errorf("unexpected uploaded object key: %q", r.URL.Path)
			}
			body, err := io.ReadAll(r.Body)
			if err != nil || !bytes.Equal(body, data) {
				t.Errorf("unexpected image upload: %v", err)
			}
			if r.Header.Get("Content-Type") != "image/png" || r.Header.Get("X-Cos-Forbid-Overwrite") != "true" {
				t.Errorf("unexpected upload headers: %v", r.Header)
			}
			w.Header().Set("X-Cos-Hash-Crc64ecma", fmt.Sprint(crc64.Checksum(body, crc64.MakeTable(crc64.ECMA))))
		case r.Method == http.MethodDelete && r.URL.Path == "/"+key:
			requests <- "delete"
			w.WriteHeader(http.StatusNoContent)
		default:
			t.Errorf("unexpected COS request: %s %s", r.Method, r.URL)
			http.NotFound(w, r)
		}
	})
	server := httptest.NewServer(handler)
	defer server.Close()
	endpoint, err := url.Parse(server.URL)
	if err != nil {
		t.Fatal(err)
	}
	bucket := newBucket(endpoint, Credentials{SecretID: "test-id", SecretKey: "test-key"})
	ctx := t.Context()
	objects, err := bucket.List(ctx, "folder/")
	if err != nil {
		t.Fatal(err)
	}
	if len(objects) != 3 || objects[0].Key != newestKey || objects[1].Key != key || objects[2].Key != oldestKey {
		t.Fatalf("objects should be sorted by time across COS pages: %+v", objects)
	}
	objectURL, err := url.Parse(objects[1].URL)
	if err != nil || objectURL.Path != "/"+key || objectURL.Fragment != "" {
		t.Fatalf("object URL did not round-trip: %v, %v", objectURL, err)
	}
	preview, mime, err := bucket.Preview(ctx, key)
	if err != nil || mime != "image/png" || !bytes.Equal(preview, data) {
		t.Fatalf("preview: %s, %v", mime, err)
	}
	localFile := filepath.Join(t.TempDir(), "截图.png")
	if err := os.WriteFile(localFile, data, 0600); err != nil {
		t.Fatal(err)
	}
	fileObject, err := bucket.UploadFile(ctx, localFile)
	if err != nil {
		t.Fatal(err)
	}
	clipboardObject, err := bucket.UploadBytes(ctx, data)
	if err != nil {
		t.Fatalf("clipboard upload: %+v, %v", clipboardObject, err)
	}
	for _, object := range []Object{fileObject, clipboardObject} {
		modifiedAt, err := time.Parse(time.RFC3339, object.LastModified)
		if err != nil || object.Key != modifiedAt.Format("2006-01-02-150405")+".png" {
			t.Errorf("object key does not match its timestamp: %q, %q", object.Key, object.LastModified)
		}
	}
	if err := bucket.Delete(ctx, key); err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"list", "list", "preview", "upload", "upload", "delete"} {
		select {
		case got := <-requests:
			if got != want {
				t.Fatalf("got operation %s, want %s", got, want)
			}
		default:
			t.Fatalf("missing operation %s", want)
		}
	}
}

func TestLegacyConfigAndDesktopSettings(t *testing.T) {
	dir := t.TempDir()
	store := ConfigStore{path: filepath.Join(dir, "app", "config.json"), legacy: filepath.Join(dir, ".cos.conf")}
	raw := []byte("[common]\nbucket=images-1250000000\nregion=ap-singapore\nsecret_id=test-id\nsecret_key=test-key\n")
	if err := os.WriteFile(store.legacy, raw, 0600); err != nil {
		t.Fatal(err)
	}
	settings, err := store.Settings()
	if err != nil || settings.Source != "cosp" || !settings.HasSecret {
		t.Fatalf("legacy settings: %+v, %v", settings, err)
	}
	update := Credentials{Bucket: "another-1250000000", Region: "ap-guangzhou", SecretID: settings.SecretID}
	if _, err := store.Save(update); err != nil {
		t.Fatal(err)
	}
	update.Region = "ap-singapore"
	if _, err := store.Save(update); err != nil {
		t.Fatal(err)
	}
	credentials, source, err := store.load()
	if err != nil || source != "desktop" || credentials.SecretKey != "test-key" || credentials.Region != "ap-singapore" {
		t.Fatalf("desktop config source=%q region=%q error=%v", source, credentials.Region, err)
	}
	update.SecretID = "new-id"
	if _, err := store.Save(update); err == nil {
		t.Fatal("changing SecretId should require its corresponding key")
	}
	actual, err := os.ReadFile(store.legacy)
	if err != nil || !bytes.Equal(actual, raw) {
		t.Fatalf("legacy config changed: %v", err)
	}
}

func TestDeleteRejectsBucketRoot(t *testing.T) {
	bucket := Bucket{}
	if err := bucket.Delete(t.Context(), "/"); err == nil {
		t.Fatal("bucket root was accepted as an object key")
	}
}
