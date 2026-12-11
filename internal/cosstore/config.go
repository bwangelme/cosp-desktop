package cosstore

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	"gopkg.in/ini.v1"
)

var errNoConfig = errors.New("请先填写 COS 连接设置")

var bucketName = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*-[0-9]+$`)
var regionName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)+$`)

type Settings struct {
	Bucket    string `json:"bucket"`
	Region    string `json:"region"`
	SecretID  string `json:"secretId"`
	HasSecret bool   `json:"hasSecret"`
	Source    string `json:"source"`
}

type Credentials struct {
	Bucket    string `json:"bucket"`
	Region    string `json:"region"`
	SecretID  string `json:"secretId"`
	SecretKey string `json:"secretKey"`
}

type savedConfig struct {
	Bucket    string `json:"bucket"`
	Region    string `json:"region"`
	SecretID  string `json:"secretId"`
	SecretKey []byte `json:"secretKey"`
}

type ConfigStore struct {
	path   string
	legacy string
}

func NewConfigStore() (ConfigStore, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return ConfigStore{}, fmt.Errorf("获取应用配置目录: %w", err)
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return ConfigStore{}, fmt.Errorf("获取用户目录: %w", err)
	}
	return ConfigStore{
		path:   filepath.Join(dir, "cosp-desktop", "config.json"),
		legacy: filepath.Join(home, ".cos.conf"),
	}, nil
}

func (s ConfigStore) load() (Credentials, string, error) {
	raw, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return s.loadLegacy()
	}
	if err != nil {
		return Credentials{}, "", fmt.Errorf("读取应用配置: %w", err)
	}
	var saved savedConfig
	if err := json.Unmarshal(raw, &saved); err != nil {
		return Credentials{}, "", errors.New("应用配置文件格式有误，请重新保存连接设置")
	}
	key, err := unprotectSecret(saved.SecretKey)
	if err != nil {
		return Credentials{}, "", fmt.Errorf("读取已保存的密钥，请重新填写 SecretKey: %w", err)
	}
	credentials := Credentials{saved.Bucket, saved.Region, saved.SecretID, key}
	return credentials, "desktop", credentials.validate()
}

func (s ConfigStore) loadLegacy() (Credentials, string, error) {
	raw, err := os.ReadFile(s.legacy)
	if errors.Is(err, os.ErrNotExist) {
		return Credentials{}, "", errNoConfig
	}
	if err != nil {
		return Credentials{}, "", fmt.Errorf("读取 .cos.conf: %w", err)
	}
	iniFile, err := ini.Load(raw)
	if err != nil {
		return Credentials{}, "", errors.New(".cos.conf 格式有误，请检查 [common] 或在应用中填写连接设置")
	}
	common := iniFile.Section("common")
	credentials := Credentials{
		Bucket:    common.Key("bucket").String(),
		Region:    common.Key("region").String(),
		SecretID:  common.Key("secret_id").String(),
		SecretKey: common.Key("secret_key").String(),
	}
	credentials.trim()
	return credentials, "cosp", credentials.validate()
}

func (s ConfigStore) Settings() (Settings, error) {
	credentials, source, err := s.load()
	if errors.Is(err, errNoConfig) {
		return Settings{}, nil
	}
	return credentials.settings(source), err
}

func (s ConfigStore) Save(credentials Credentials) (Settings, error) {
	credentials.trim()
	if credentials.SecretKey == "" {
		previous, _, err := s.load()
		if err != nil || credentials.SecretID != previous.SecretID {
			return Settings{}, errors.New("请输入当前 SecretId 对应的 SecretKey")
		}
		credentials.SecretKey = previous.SecretKey
	}
	if err := credentials.validate(); err != nil {
		return Settings{}, err
	}
	secret, err := protectSecret(credentials.SecretKey)
	if err != nil {
		return Settings{}, fmt.Errorf("保护 SecretKey: %w", err)
	}
	raw, err := json.MarshalIndent(savedConfig{credentials.Bucket, credentials.Region, credentials.SecretID, secret}, "", "  ")
	if err != nil {
		return Settings{}, fmt.Errorf("编码应用配置: %w", err)
	}
	if err := writeConfig(s.path, raw); err != nil {
		return Settings{}, fmt.Errorf("保存应用配置: %w", err)
	}
	return credentials.settings("desktop"), nil
}

func (c *Credentials) trim() {
	c.Bucket = strings.TrimSpace(c.Bucket)
	c.Region = strings.TrimSpace(c.Region)
	c.SecretID = strings.TrimSpace(c.SecretID)
	c.SecretKey = strings.TrimSpace(c.SecretKey)
}

func (c Credentials) validate() error {
	switch {
	case !bucketName.MatchString(c.Bucket):
		return errors.New("Bucket 请输入包含 APPID 的完整名称，例如 images-1250000000")
	case !regionName.MatchString(c.Region):
		return errors.New("Region 请输入 COS 地域标识，例如 ap-singapore")
	case c.SecretID == "" || c.SecretKey == "":
		return errors.New("请输入 SecretId 和 SecretKey")
	}
	return nil
}

func (c Credentials) settings(source string) Settings {
	return Settings{c.Bucket, c.Region, c.SecretID, c.SecretKey != "", source}
}

func writeConfig(path string, raw []byte) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, ".config-*")
	if err != nil {
		return err
	}
	// After a successful rename the temporary path is already gone.
	defer os.Remove(file.Name())
	_, writeErr := file.Write(raw)
	if err := errors.Join(writeErr, file.Close()); err != nil {
		return err
	}
	return os.Rename(file.Name(), path)
}
