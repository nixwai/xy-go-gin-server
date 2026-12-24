// Package config loads and validates application configuration.
package config

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"go.yaml.in/yaml/v3"
)

// Config contains the runtime settings used by the HTTP service.
type Config struct {
	App       AppConfig
	CORS      CORSConfig
	Database  DatabaseConfig
	JWT       JWTConfig
	Auth      AuthConfig
	Wechat    WechatConfig
	Swagger   SwaggerConfig
	OSS       OSSConfig
	Image     ImageConfig
	Throttler ThrottlerConfig
}

type AppConfig struct {
	Environment   string
	Port          int
	GlobalPrefix  string
	JSONBodyLimit int64
}
type CORSConfig struct{ Origins []string }
type DatabaseConfig struct {
	Enabled    bool
	Host       string
	Port       int
	Username   string
	Password   string
	Database   string
	DSN        string
	MigrateURL string
}
type JWTConfig struct {
	Secret     string
	AccessTTL  time.Duration
	RefreshTTL time.Duration
}
type AuthConfig struct {
	RSAPrivateKey       *rsa.PrivateKey
	RSAPrivateKeyBase64 string
}
type WechatConfig struct {
	Enabled   bool
	AppID     string
	AppSecret string
}
type SwaggerConfig struct {
	Enabled bool
	Path    string
}
type OSSConfig struct {
	Region          string
	Bucket          string
	AccessKeyID     string
	AccessKeySecret string
	PublicBaseURL   string
}
type ImageConfig struct {
	Quality     int
	MaxWidth    int
	MaxHeight   int
	MaxFileSize int64
	MaxFiles    int
}
type ThrottlerConfig struct {
	TTL   time.Duration
	Limit int
}

// Load builds configuration from the current working directory.
func Load() (Config, error) { return LoadFrom(".", environmentMap(os.Environ())) }

// LoadFrom builds configuration without changing the caller's environment.
func LoadFrom(cwd string, runtime map[string]string) (Config, error) {
	values := map[string]string{}
	envName := runtime["NODE_ENV"]
	if envName == "" {
		envName = "development"
	}
	if envName == "production" {
		for _, key := range []string{"DB_HOST", "DB_PORT", "DB_USERNAME", "DB_PASSWORD", "DB_DATABASE"} {
			if strings.TrimSpace(runtime[key]) == "" {
				return Config{}, fmt.Errorf("????????????%s", key)
			}
		}
	}
	if envName != "production" {
		names := []string{".env"}
		if envName == "test" {
			names = []string{".env.test"}
		} else {
			names = []string{".env", ".env.development"}
		}
		for _, name := range names {
			loadEnvFile(values, filepath.Join(cwd, name))
		}
		if envName == "test" {
			loadEnvFile(values, filepath.Join(cwd, ".env.test.local"))
		} else {
			loadEnvFile(values, filepath.Join(cwd, ".env.development.local"))
		}
	}
	for key, value := range runtime {
		values[key] = value
	}
	if runtime["NODE_ENV"] != "" {
		envName = runtime["NODE_ENV"]
	} else if values["NODE_ENV"] != "" {
		envName = values["NODE_ENV"]
	}
	if envName == "" {
		envName = "development"
	}
	defaults := map[string]any{}
	if data, err := os.ReadFile(filepath.Join(cwd, "config", "config.yaml")); err == nil {
		if err := yaml.Unmarshal(data, &defaults); err != nil {
			return Config{}, fmt.Errorf("parse config/config.yaml: %w", err)
		}
	}
	cfg := Config{
		App:       AppConfig{Environment: envName, Port: intValue(values, "PORT", intValue(values, "APP_PORT", nestedInt(defaults, "app", "port", 3000))), GlobalPrefix: nestedString(defaults, "app", "globalPrefix", "api"), JSONBodyLimit: int64Value(values, "APP_JSON_BODY_LIMIT", int64(nestedInt(defaults, "app", "jsonBodyLimit", 2113536)))},
		CORS:      CORSConfig{Origins: originsValue(values["CORS_ORIGINS"], nestedStringSlice(defaults, "cors", "origins"))},
		Database:  DatabaseConfig{Enabled: envName != "test" && boolValue(values, "DB_ENABLED", nestedBool(defaults, "database", "enabled", true)), Host: stringValue(values, "DB_HOST", nestedString(defaults, "database", "host", "localhost")), Port: intValue(values, "DB_PORT", nestedInt(defaults, "database", "port", 3306)), Username: stringValue(values, "DB_USERNAME", nestedString(defaults, "database", "username", "root")), Password: stringValue(values, "DB_PASSWORD", nestedString(defaults, "database", "password", "")), Database: stringValue(values, "DB_DATABASE", nestedString(defaults, "database", "database", "app"))},
		JWT:       JWTConfig{Secret: values["JWT_SECRET"], AccessTTL: durationValue(values["JWT_ACCESS_TOKEN_EXPIRES_IN"], nestedString(defaults, "jwt", "accessTokenExpiresIn", "15m")), RefreshTTL: durationValue(values["JWT_REFRESH_TOKEN_EXPIRES_IN"], nestedString(defaults, "jwt", "refreshTokenExpiresIn", "7d"))},
		Wechat:    WechatConfig{Enabled: boolValue(values, "WECHAT_LOGIN_ENABLED", nestedBool(defaults, "wechat", "enabled", false)), AppID: values["WECHAT_APP_ID"], AppSecret: values["WECHAT_APP_SECRET"]},
		Swagger:   SwaggerConfig{Enabled: boolValue(values, "SWAGGER_ENABLED", nestedBool(defaults, "swagger", "enabled", true)), Path: nestedString(defaults, "swagger", "path", "docs")},
		OSS:       OSSConfig{Region: values["OSS_REGION"], Bucket: values["OSS_BUCKET"], AccessKeyID: values["OSS_ACCESS_KEY_ID"], AccessKeySecret: values["OSS_ACCESS_KEY_SECRET"], PublicBaseURL: values["OSS_PUBLIC_BASE_URL"]},
		Image:     ImageConfig{Quality: intValue(values, "IMAGE_QUALITY", nestedInt(defaults, "image", "quality", 75)), MaxWidth: intValue(values, "IMAGE_MAX_WIDTH", nestedInt(defaults, "image", "maxWidth", 3840)), MaxHeight: intValue(values, "IMAGE_MAX_HEIGHT", nestedInt(defaults, "image", "maxHeight", 2160)), MaxFileSize: int64Value(values, "IMAGE_MAX_FILE_SIZE", int64(nestedInt(defaults, "image", "maxFileSize", 30*1024*1024))), MaxFiles: intValue(values, "IMAGE_MAX_FILES", nestedInt(defaults, "image", "maxFiles", 50))},
		Throttler: ThrottlerConfig{TTL: durationMilliseconds(values["THROTTLE_TTL"], nestedInt(defaults, "throttler", "ttl", 60000)), Limit: intValue(values, "THROTTLE_LIMIT", nestedInt(defaults, "throttler", "limit", 100))},
	}
	cfg.Auth.RSAPrivateKeyBase64 = values["AUTH_RSA_PRIVATE_KEY"]
	if cfg.Database.Host != "" && cfg.Database.Username != "" && cfg.Database.Database != "" {
		cfg.Database.DSN = fmt.Sprintf("%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=UTC", cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)
		cfg.Database.MigrateURL = fmt.Sprintf("mysql://%s:%s@tcp(%s:%d)/%s?charset=utf8mb4&parseTime=True&loc=UTC", cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, cfg.Database.Port, cfg.Database.Database)
	}
	if cfg.JWT.Secret == "" || len(cfg.JWT.Secret) < 32 {
		return Config{}, errors.New("JWT_SECRET must be at least 32 bytes")
	}
	if cfg.App.Environment != "test" && !cfg.Database.Enabled {
		return Config{}, errors.New("开发和生产环境必须显式启用数据库")
	}
	if cfg.Auth.RSAPrivateKeyBase64 == "" {
		return Config{}, errors.New("AUTH_RSA_PRIVATE_KEY is required")
	}
	key, err := parseRSA(cfg.Auth.RSAPrivateKeyBase64)
	if err != nil {
		return Config{}, err
	}
	cfg.Auth.RSAPrivateKey = key
	if cfg.Wechat.Enabled && (cfg.Wechat.AppID == "" || cfg.Wechat.AppSecret == "") {
		return Config{}, errors.New("启用微信登录时必须提供 WECHAT_APP_ID 和 WECHAT_APP_SECRET")
	}
	if cfg.App.Port < 1 || cfg.App.Port > 65535 || cfg.Database.Port < 1 || cfg.Database.Port > 65535 {
		return Config{}, errors.New("port is invalid")
	}
	if cfg.Image.Quality < 1 || cfg.Image.Quality > 100 || cfg.Image.MaxFileSize <= 0 || cfg.Image.MaxFiles <= 0 || cfg.Throttler.TTL <= 0 || cfg.Throttler.Limit <= 0 {
		return Config{}, errors.New("image or throttler configuration is invalid")
	}
	return cfg, nil
}

func loadEnvFile(dst map[string]string, name string) {
	data, err := os.ReadFile(name)
	if err != nil {
		return
	}
	parsed, err := godotenv.Unmarshal(string(data))
	if err != nil {
		return
	}
	for key, value := range parsed {
		dst[key] = value
	}
}
func environmentMap(items []string) map[string]string {
	out := map[string]string{}
	for _, item := range items {
		pair := strings.SplitN(item, "=", 2)
		if len(pair) == 2 {
			out[pair[0]] = pair[1]
		}
	}
	return out
}
func parseRSA(value string) (*rsa.PrivateKey, error) {
	raw, err := base64.StdEncoding.DecodeString(value)
	if err != nil {
		return nil, errors.New("AUTH_RSA_PRIVATE_KEY 配置无效")
	}
	key, err := x509.ParsePKCS8PrivateKey(raw)
	if err != nil {
		return nil, errors.New("AUTH_RSA_PRIVATE_KEY 配置无效")
	}
	private, ok := key.(*rsa.PrivateKey)
	if !ok || private.N.BitLen() != 2048 {
		return nil, errors.New("AUTH_RSA_PRIVATE_KEY 配置无效")
	}
	return private, nil
}
func stringValue(m map[string]string, key, def string) string {
	if value, ok := m[key]; ok {
		return value
	}
	return def
}
func intValue(m map[string]string, key string, def int) int {
	value := stringValue(m, key, "")
	if value == "" {
		return def
	}
	n, _ := strconv.Atoi(value)
	return n
}
func int64Value(m map[string]string, key string, def int64) int64 {
	value := stringValue(m, key, "")
	if value == "" {
		return def
	}
	n, _ := strconv.ParseInt(value, 10, 64)
	return n
}
func boolValue(m map[string]string, key string, def bool) bool {
	value, ok := m[key]
	if !ok {
		return def
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return def
	}
	return parsed
}
func durationValue(value, def string) time.Duration {
	if value == "" {
		value = def
	}
	d, err := time.ParseDuration(value)
	if err != nil {
		switch value[len(value)-1:] {
		case "d":
			n, _ := strconv.Atoi(value[:len(value)-1])
			return time.Duration(n) * 24 * time.Hour
		case "m":
			n, _ := strconv.Atoi(value[:len(value)-1])
			return time.Duration(n) * time.Minute
		}
	}
	return d
}
func durationMilliseconds(value string, def int) time.Duration {
	if value == "" {
		return time.Duration(def) * time.Millisecond
	}
	n, err := strconv.Atoi(value)
	if err != nil {
		return time.Duration(def) * time.Millisecond
	}
	return time.Duration(n) * time.Millisecond
}
func originsValue(value string, def []string) []string {
	if value == "" {
		return append([]string(nil), def...)
	}
	parts := strings.Split(value, ",")
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		if strings.TrimSpace(part) != "" {
			out = append(out, strings.TrimSpace(part))
		}
	}
	return out
}
func nested(root map[string]any, group, key string) any {
	v, ok := root[group].(map[string]any)
	if !ok {
		return nil
	}
	return v[key]
}
func nestedString(root map[string]any, group, key, def string) string {
	if value, ok := nested(root, group, key).(string); ok {
		return value
	}
	return def
}
func nestedInt(root map[string]any, group, key string, def int) int {
	switch value := nested(root, group, key).(type) {
	case int:
		return value
	case int64:
		return int(value)
	case uint64:
		return int(value)
	case float64:
		return int(value)
	}
	return def
}
func nestedBool(root map[string]any, group, key string, def bool) bool {
	if value, ok := nested(root, group, key).(bool); ok {
		return value
	}
	return def
}
func nestedStringSlice(root map[string]any, group, key string) []string {
	value, ok := nested(root, group, key).([]any)
	if !ok {
		return nil
	}
	out := make([]string, 0, len(value))
	for _, item := range value {
		if text, ok := item.(string); ok {
			out = append(out, text)
		}
	}
	return out
}
