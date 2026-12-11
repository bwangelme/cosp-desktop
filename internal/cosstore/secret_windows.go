package cosstore

import (
	"bytes"
	"errors"
	"unsafe"

	"golang.org/x/sys/windows"
)

func protectSecret(secret string) ([]byte, error) {
	var output windows.DataBlob
	input := []byte(secret)
	blob := windows.DataBlob{Size: uint32(len(input)), Data: &input[0]}
	if err := windows.CryptProtectData(&blob, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output); err != nil {
		return nil, err
	}
	return copyDataBlob(output)
}

func unprotectSecret(secret []byte) (string, error) {
	if len(secret) == 0 {
		return "", errors.New("密钥为空")
	}
	var output windows.DataBlob
	blob := windows.DataBlob{Size: uint32(len(secret)), Data: &secret[0]}
	if err := windows.CryptUnprotectData(&blob, nil, nil, 0, nil, windows.CRYPTPROTECT_UI_FORBIDDEN, &output); err != nil {
		return "", err
	}
	plain, err := copyDataBlob(output)
	return string(plain), err
}

func copyDataBlob(blob windows.DataBlob) ([]byte, error) {
	data := bytes.Clone(unsafe.Slice(blob.Data, int(blob.Size)))
	_, err := windows.LocalFree(windows.Handle(uintptr(unsafe.Pointer(blob.Data))))
	return data, err
}
