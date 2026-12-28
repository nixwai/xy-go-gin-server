// Package config 加载并校验应用配置。
package config

import (
	"crypto/rsa"
	"crypto/x509"
	"encoding/base64"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"go.yaml.in/yaml/v3"
)

const imageUploadMaxBytes int64 = 30 * 1024 * 1024

var (
	weakProductionSecretPattern = regexp.MustCompile(`(?i)replace-with|change-me|test-only|example|default-secret`)
	durationPattern             = regexp.MustCompile(`^([0-9]+)([smhd])$`)
	rsaBase64Pattern            = regexp.MustCompile(`^(?:[A-Za-z0-9+/]{4})*(?:[A-Za-z0-9+/]{2}==|[A-Za-z0-9+/]{3}=)?$`)
)

// Config 保存 HTTP 服务使用的运行时配置。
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

// AppConfig 保存 HTTP 服务的基础运行配置。
type AppConfig struct {
	// Environment 是运行环境，支持 development、production 和 test。
	Environment string
	// Port 是 HTTP 服务监听端口。
	Port int
	// GlobalPrefix 是业务 API 的路由前缀。
	GlobalPrefix string
	// JSONBodyLimit 是 JSON 请求体的最大字节数。
	JSONBodyLimit int64
}

// CORSConfig 保存允许跨域访问的来源列表。
type CORSConfig struct{ Origins []string }

// DatabaseConfig 保存 MySQL 连接与启用配置。
type DatabaseConfig struct {
	Enabled bool
	Host    string
	// Port 是 MySQL 监听端口。
	Port     int
	Username string
	Password string
	Database string
	// DSN 是根据连接字段构造的 go-sql-driver 连接串。
	DSN string
}

// JWTConfig 保存 JWT 密钥及访问、刷新令牌有效期。
type JWTConfig struct {
	Secret string
	// AccessTTL 是访问令牌有效期。
	AccessTTL time.Duration
	// RefreshTTL 是刷新令牌有效期。
	RefreshTTL time.Duration
}

// AuthConfig 保存管理员登录密码传输所需的 RSA 私钥配置。
type AuthConfig struct {
	RSAPrivateKey       *rsa.PrivateKey
	RSAPrivateKeyBase64 string
}

// WechatConfig 保存微信登录开关与应用凭据。
type WechatConfig struct {
	Enabled   bool
	AppID     string
	AppSecret string
}

// SwaggerConfig 保存 Swagger UI 与 OpenAPI JSON 路由配置。
type SwaggerConfig struct {
	Enabled bool
	Path    string
}

// OSSConfig 保存阿里云 OSS 访问与公网地址配置。
type OSSConfig struct {
	Region          string
	Bucket          string
	AccessKeyID     string
	AccessKeySecret string
	PublicBaseURL   string
}

// ImageConfig 保存图片质量、尺寸、文件大小与数量限制。
type ImageConfig struct {
	// Quality 是输出图片质量，取值范围为 1 到 100。
	Quality int
	// MaxWidth 是输出图片最大宽度，单位为像素。
	MaxWidth int
	// MaxHeight 是输出图片最大高度，单位为像素。
	MaxHeight int
	// MaxFileSize 是单个图片文件的最大字节数。
	MaxFileSize int64
	// MaxFiles 是单次上传允许的最大文件数。
	MaxFiles int
}

// ThrottlerConfig 保存限流时间窗口与请求上限。
type ThrottlerConfig struct {
	// TTL 是固定限流窗口长度。
	TTL time.Duration
	// Limit 是每个窗口内允许的最大请求数。
	Limit int
}

// Load 从当前工作目录构建配置。
func Load() (Config, error) { return LoadFrom(".", environmentMap(os.Environ())) }

// LoadFrom 从指定目录构建配置，且不修改调用方进程环境。
func LoadFrom(cwd string, runtime map[string]string) (Config, error) {
	values := map[string]string{}
	runtimeEnv, runtimeHasEnv := runtime["NODE_ENV"]
	loadEnvName := runtimeEnv
	if loadEnvName == "" {
		loadEnvName = "development"
	}
	if !isSupportedEnvironment(loadEnvName) {
		return Config{}, fmt.Errorf("不支持的运行环境：%s", loadEnvName)
	}
	if loadEnvName != "production" {
		names := []string{".env"}
		if loadEnvName == "test" {
			names = []string{".env.test"}
		} else {
			names = []string{".env", ".env.development"}
		}
		for _, name := range names {
			loadEnvFile(values, filepath.Join(cwd, name))
		}
		if loadEnvName == "test" {
			loadEnvFile(values, filepath.Join(cwd, ".env.test.local"))
		} else {
			loadEnvFile(values, filepath.Join(cwd, ".env.development.local"))
		}
	}
	for key, value := range runtime {
		values[key] = value
	}
	envName := "development"
	if runtimeHasEnv {
		envName = runtimeEnv
	} else if fileEnv, ok := values["NODE_ENV"]; ok {
		envName = fileEnv
	}
	if !isSupportedEnvironment(envName) {
		return Config{}, fmt.Errorf("不支持的运行环境：%s", envName)
	}

	defaults := map[string]any{}
	if data, err := os.ReadFile(filepath.Join(cwd, "config", "config.yaml")); err == nil {
		if err := yaml.Unmarshal(data, &defaults); err != nil {
			return Config{}, fmt.Errorf("parse config/config.yaml: %w", err)
		}
	}

	portDefault := nestedInt(defaults, "app", "port", 3000)
	port, err := intValue(values, "APP_PORT", portDefault, 1, 65535)
	if err != nil {
		return Config{}, err
	}
	if _, exists := values["PORT"]; exists {
		port, err = intValue(values, "PORT", port, 1, 65535)
		if err != nil {
			return Config{}, err
		}
	}
	bodyLimit, err := int64Value(values, "APP_JSON_BODY_LIMIT", int64(nestedInt(defaults, "app", "jsonBodyLimit", 2113536)), 1, 0)
	if err != nil {
		return Config{}, err
	}
	corsRaw, corsSet := values["CORS_ORIGINS"]
	origins, err := originsValue(corsRaw, corsSet, nestedStringSlice(defaults, "cors", "origins"))
	if err != nil {
		return Config{}, err
	}

	dbEnabled := envName != "test" && nestedBool(defaults, "database", "enabled", true)
	if raw, exists := values["DB_ENABLED"]; exists {
		parsed, parseErr := parseBool(raw)
		if parseErr != nil {
			return Config{}, fmt.Errorf("DB_ENABLED 配置无效")
		}
		dbEnabled = envName != "test" && parsed
	}
	if envName != "test" && (!hasKey(values, "DB_ENABLED") || !dbEnabled) {
		return Config{}, errors.New("开发和生产环境必须显式启用数据库")
	}
	if envName == "production" {
		missing := make([]string, 0)
		for _, key := range []string{"DB_HOST", "DB_PORT", "DB_USERNAME", "DB_PASSWORD", "DB_DATABASE"} {
			if strings.TrimSpace(values[key]) == "" {
				missing = append(missing, key)
			}
		}
		if len(missing) > 0 {
			return Config{}, fmt.Errorf("生产环境缺少数据库配置：%s", strings.Join(missing, ", "))
		}
	}
	if envName == "test" {
		dbEnabled = false
	}
	dbPort, err := intValue(values, "DB_PORT", nestedInt(defaults, "database", "port", 3306), 1, 65535)
	if err != nil {
		return Config{}, err
	}
	cfg := Config{
		App: AppConfig{
			Environment:   envName,
			Port:          port,
			GlobalPrefix:  nestedString(defaults, "app", "globalPrefix", "api"),
			JSONBodyLimit: bodyLimit,
		},
		CORS: CORSConfig{Origins: origins},
		Database: DatabaseConfig{
			Enabled:  dbEnabled,
			Host:     stringValue(values, "DB_HOST", nestedString(defaults, "database", "host", "localhost")),
			Port:     dbPort,
			Username: stringValue(values, "DB_USERNAME", nestedString(defaults, "database", "username", "root")),
			Password: stringValue(values, "DB_PASSWORD", nestedString(defaults, "database", "password", "")),
			Database: stringValue(values, "DB_DATABASE", nestedString(defaults, "database", "database", "app")),
		},
		JWT: JWTConfig{
			Secret:     values["JWT_SECRET"],
			AccessTTL:  time.Duration(0),
			RefreshTTL: time.Duration(0),
		},
		Wechat: WechatConfig{
			Enabled:   nestedBool(defaults, "wechat", "enabled", false),
			AppID:     stringValue(values, "WECHAT_APP_ID", nestedString(defaults, "wechat", "appId", "")),
			AppSecret: stringValue(values, "WECHAT_APP_SECRET", nestedString(defaults, "wechat", "appSecret", "")),
		},
		Swagger: SwaggerConfig{
			Enabled: nestedBool(defaults, "swagger", "enabled", true),
			Path:    nestedString(defaults, "swagger", "path", "docs"),
		},
		OSS: OSSConfig{
			Region:          stringValue(values, "OSS_REGION", nestedString(defaults, "oss", "region", "")),
			Bucket:          stringValue(values, "OSS_BUCKET", nestedString(defaults, "oss", "bucket", "")),
			AccessKeyID:     stringValue(values, "OSS_ACCESS_KEY_ID", nestedString(defaults, "oss", "accessKeyId", "")),
			AccessKeySecret: stringValue(values, "OSS_ACCESS_KEY_SECRET", nestedString(defaults, "oss", "accessKeySecret", "")),
			PublicBaseURL:   stringValue(values, "OSS_PUBLIC_BASE_URL", nestedString(defaults, "oss", "publicBaseUrl", "")),
		},
		Image: ImageConfig{
			Quality:     nestedInt(defaults, "image", "quality", 75),
			MaxWidth:    nestedInt(defaults, "image", "maxWidth", 3840),
			MaxHeight:   nestedInt(defaults, "image", "maxHeight", 2160),
			MaxFileSize: int64(nestedInt(defaults, "image", "maxFileSize", int(imageUploadMaxBytes))),
			MaxFiles:    nestedInt(defaults, "image", "maxFiles", 50),
		},
		Throttler: ThrottlerConfig{
			TTL:   time.Duration(nestedInt(defaults, "throttler", "ttl", 60000)) * time.Millisecond,
			Limit: nestedInt(defaults, "throttler", "limit", 100),
		},
	}

	if cfg.JWT.AccessTTL, err = durationValue(values, "JWT_ACCESS_TOKEN_EXPIRES_IN", nestedString(defaults, "jwt", "accessTokenExpiresIn", "15m")); err != nil {
		return Config{}, err
	}
	if cfg.JWT.RefreshTTL, err = durationValue(values, "JWT_REFRESH_TOKEN_EXPIRES_IN", nestedString(defaults, "jwt", "refreshTokenExpiresIn", "7d")); err != nil {
		return Config{}, err
	}
	if raw, exists := values["WECHAT_LOGIN_ENABLED"]; exists {
		cfg.Wechat.Enabled, err = parseBool(raw)
		if err != nil {
			return Config{}, errors.New("WECHAT_LOGIN_ENABLED 配置无效")
		}
	}
	if raw, exists := values["SWAGGER_ENABLED"]; exists {
		cfg.Swagger.Enabled, err = parseBool(raw)
		if err != nil {
			return Config{}, errors.New("SWAGGER_ENABLED 配置无效")
		}
	}
	if cfg.Image.Quality, err = intValue(values, "IMAGE_QUALITY", cfg.Image.Quality, 1, 100); err != nil {
		return Config{}, err
	}
	if cfg.Image.MaxWidth, err = intValue(values, "IMAGE_MAX_WIDTH", cfg.Image.MaxWidth, 1, 0); err != nil {
		return Config{}, err
	}
	if cfg.Image.MaxHeight, err = intValue(values, "IMAGE_MAX_HEIGHT", cfg.Image.MaxHeight, 1, 0); err != nil {
		return Config{}, err
	}
	if cfg.Image.MaxFileSize, err = int64Value(values, "IMAGE_MAX_FILE_SIZE", cfg.Image.MaxFileSize, 1, 0); err != nil {
		return Config{}, err
	}
	if cfg.Image.MaxFileSize > imageUploadMaxBytes {
		cfg.Image.MaxFileSize = imageUploadMaxBytes
	}
	if cfg.Image.MaxFiles, err = intValue(values, "IMAGE_MAX_FILES", cfg.Image.MaxFiles, 1, 0); err != nil {
		return Config{}, err
	}
	ttl, err := intValue(values, "THROTTLE_TTL", int(cfg.Throttler.TTL/time.Millisecond), 1, 0)
	if err != nil {
		return Config{}, err
	}
	cfg.Throttler.TTL = time.Duration(ttl) * time.Millisecond
	if cfg.Throttler.Limit, err = intValue(values, "THROTTLE_LIMIT", cfg.Throttler.Limit, 1, 0); err != nil {
		return Config{}, err
	}

	if strings.TrimSpace(cfg.App.GlobalPrefix) == "" {
		return Config{}, errors.New("app.globalPrefix 不能为空")
	}
	if strings.TrimSpace(cfg.Swagger.Path) == "" {
		return Config{}, errors.New("swagger.path 不能为空")
	}
	if cfg.Database.Enabled && (strings.TrimSpace(cfg.Database.Host) == "" || strings.TrimSpace(cfg.Database.Username) == "" || strings.TrimSpace(cfg.Database.Password) == "" || strings.TrimSpace(cfg.Database.Database) == "") {
		return Config{}, errors.New("启用数据库时必须提供完整连接配置")
	}
	if cfg.Database.Host != "" && cfg.Database.Username != "" && cfg.Database.Database != "" {
		cfg.Database.DSN = MySQLDSN(cfg.Database.Username, cfg.Database.Password, cfg.Database.Host, strconv.Itoa(cfg.Database.Port), cfg.Database.Database)
	}
	if len([]rune(cfg.JWT.Secret)) < 32 {
		return Config{}, errors.New("JWT_SECRET 长度不能少于 32 个字符")
	}
	if cfg.App.Environment == "production" && weakProductionSecretPattern.MatchString(cfg.JWT.Secret) {
		return Config{}, errors.New("生产环境禁止使用占位或测试 JWT 密钥")
	}
	if cfg.Wechat.Enabled && (strings.TrimSpace(cfg.Wechat.AppID) == "" || strings.TrimSpace(cfg.Wechat.AppSecret) == "") {
		return Config{}, errors.New("启用微信登录时必须提供 WECHAT_APP_ID 和 WECHAT_APP_SECRET")
	}
	if cfg.OSS.PublicBaseURL != "" && !validAbsoluteURI(cfg.OSS.PublicBaseURL) {
		return Config{}, errors.New("OSS_PUBLIC_BASE_URL 必须是合法的 URI")
	}
	if cfg.App.Environment == "production" && (strings.TrimSpace(cfg.OSS.Region) == "" || strings.TrimSpace(cfg.OSS.Bucket) == "" || strings.TrimSpace(cfg.OSS.AccessKeyID) == "" || strings.TrimSpace(cfg.OSS.AccessKeySecret) == "") {
		return Config{}, errors.New("生产环境必须提供完整的 OSS 配置")
	}
	cfg.Auth.RSAPrivateKeyBase64 = values["AUTH_RSA_PRIVATE_KEY"]
	if cfg.Auth.RSAPrivateKeyBase64 == "" {
		return Config{}, errors.New("AUTH_RSA_PRIVATE_KEY is required")
	}
	key, err := parseRSA(cfg.Auth.RSAPrivateKeyBase64)
	if err != nil {
		return Config{}, err
	}
	cfg.Auth.RSAPrivateKey = key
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
	if !rsaBase64Pattern.MatchString(value) {
		return nil, errors.New("AUTH_RSA_PRIVATE_KEY 配置无效")
	}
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
func isSupportedEnvironment(value string) bool {
	return value == "development" || value == "test" || value == "production"
}
func hasKey(m map[string]string, key string) bool { _, ok := m[key]; return ok }
func stringValue(m map[string]string, key, def string) string {
	if value, ok := m[key]; ok {
		return value
	}
	return def
}
func intValue(m map[string]string, key string, def, min, max int) (int, error) {
	raw, ok := m[key]
	if !ok {
		if def < min || (max > 0 && def > max) {
			return 0, fmt.Errorf("%s 配置无效", key)
		}
		return def, nil
	}
	value, err := parseInteger(raw)
	if err != nil || value < min || (max > 0 && value > max) {
		return 0, fmt.Errorf("%s 配置无效", key)
	}
	return value, nil
}
func int64Value(m map[string]string, key string, def, min, max int64) (int64, error) {
	raw, ok := m[key]
	if !ok {
		if def < min || (max > 0 && def > max) {
			return 0, fmt.Errorf("%s 配置无效", key)
		}
		return def, nil
	}
	value, err := parseInteger64(raw)
	if err != nil || value < min || (max > 0 && value > max) {
		return 0, fmt.Errorf("%s 配置无效", key)
	}
	return value, nil
}
func parseBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "true":
		return true, nil
	case "false":
		return false, nil
	default:
		return false, errors.New("invalid boolean")
	}
}
func parseInteger(raw string) (int, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil || value < -2147483648 || value > 2147483647 {
		return 0, errors.New("invalid integer")
	}
	return int(value), nil
}
func parseInteger64(raw string) (int64, error) {
	value, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64)
	if err != nil {
		return 0, errors.New("invalid integer")
	}
	return value, nil
}
func durationValue(m map[string]string, key, def string) (time.Duration, error) {
	value := def
	if raw, ok := m[key]; ok {
		value = raw
	}
	value = strings.TrimSpace(value)
	match := durationPattern.FindStringSubmatch(value)
	if match == nil {
		return 0, fmt.Errorf("%s 配置无效", key)
	}
	amount, err := strconv.ParseInt(match[1], 10, 64)
	if err != nil || amount <= 0 {
		return 0, fmt.Errorf("%s 配置无效", key)
	}
	multiplier := time.Second
	switch match[2] {
	case "m":
		multiplier = time.Minute
	case "h":
		multiplier = time.Hour
	case "d":
		multiplier = 24 * time.Hour
	}
	const maxDuration = time.Duration(1<<63 - 1)
	if amount > int64(maxDuration/multiplier) {
		return 0, fmt.Errorf("%s 配置无效", key)
	}
	return time.Duration(amount) * multiplier, nil
}
func originsValue(raw string, provided bool, defaults []string) ([]string, error) {
	parts := defaults
	if provided {
		parts = strings.Split(raw, ",")
	}
	out := make([]string, 0, len(parts))
	for _, part := range parts {
		value := strings.TrimSpace(part)
		if value == "" {
			continue
		}
		if !validAbsoluteURI(value) {
			return nil, errors.New("CORS_ORIGINS 必须是合法的 URI 列表")
		}
		out = append(out, value)
	}
	return out, nil
}
func validAbsoluteURI(value string) bool {
	return validJoiURI(value)
}

// validJoiURI 判断字符串是否为不带相对路径的绝对 URI。
func validJoiURI(value string) bool {
	if value == "" {
		return false
	}
	colon := strings.IndexByte(value, ':')
	if colon <= 0 {
		return false
	}
	scheme := value[:colon]
	if !validJoiScheme(scheme) {
		return false
	}
	rest := value[colon+1:]
	lowerScheme := strings.ToLower(scheme)
	if lowerScheme == "http" || lowerScheme == "https" {
		if !strings.HasPrefix(rest, "//") || strings.HasPrefix(rest, "///") || len(rest) == 2 {
			return false
		}
	}
	if rest == "" {
		return false
	}
	fragment := ""
	if index := strings.IndexByte(rest, '#'); index >= 0 {
		fragment = rest[index+1:]
		rest = rest[:index]
	}
	query := ""
	if index := strings.IndexByte(rest, '?'); index >= 0 {
		query = rest[index+1:]
		rest = rest[:index]
	}
	if !validJoiQueryOrFragment(query) || !validJoiQueryOrFragment(fragment) || rest == "" {
		return false
	}
	if strings.HasPrefix(rest, "///") {
		return validJoiPathAbEmpty(rest[2:])
	}
	if strings.HasPrefix(rest, "//") {
		authorityPath := rest[2:]
		authority := authorityPath
		path := ""
		if slash := strings.IndexByte(authorityPath, '/'); slash >= 0 {
			authority = authorityPath[:slash]
			path = authorityPath[slash:]
		}
		return validJoiAuthority(authority) && validJoiPathAbEmpty(path)
	}
	if strings.HasPrefix(rest, "/") {
		return validJoiPathAbsolute(rest)
	}
	return validJoiPathRootless(rest)
}

func validJoiScheme(value string) bool {
	if value == "" || !isASCIIAlpha(value[0]) {
		return false
	}
	for index := 1; index < len(value); index++ {
		char := value[index]
		if isASCIIAlpha(char) || char >= '0' && char <= '9' || char == '+' || char == '-' || char == '.' {
			continue
		}
		return false
	}
	return true
}

func isASCIIAlpha(char byte) bool {
	return char >= 'a' && char <= 'z' || char >= 'A' && char <= 'Z'
}

func validJoiPchar(r rune) bool {
	if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
		return true
	}
	switch r {
	case '-', '.', '_', '~', '%', '!', '$', '&', '\'', '(', ')', '*', '+', ',', ';', '=', ':', '@':
		return true
	}
	return false
}

func validJoiRegNameChar(r rune) bool {
	return validJoiPchar(r) && r != ':' && r != '@'
}

func validJoiPathAbEmpty(value string) bool {
	for _, r := range value {
		if r != '/' && !validJoiPchar(r) {
			return false
		}
	}
	return true
}

func validJoiPathAbsolute(value string) bool {
	if value == "/" {
		return true
	}
	if !strings.HasPrefix(value, "/") || strings.HasPrefix(value, "//") {
		return false
	}
	return validJoiPathAbEmpty(value[1:])
}

func validJoiPathRootless(value string) bool {
	if value == "" || value[0] == '/' {
		return false
	}
	return validJoiPathAbEmpty(value)
}

func validJoiQueryOrFragment(value string) bool {
	for _, r := range value {
		if r != '/' && r != '?' && !validJoiPchar(r) {
			return false
		}
	}
	return true
}

func validJoiAuthority(value string) bool {
	if value == "" || strings.Count(value, "@") > 1 {
		return false
	}
	hostPort := value
	if at := strings.IndexByte(value, '@'); at >= 0 {
		userInfo := value[:at]
		for _, r := range userInfo {
			if !validJoiPchar(r) || r == '@' {
				return false
			}
		}
		hostPort = value[at+1:]
	}
	if hostPort == "" {
		return false
	}
	if strings.HasPrefix(hostPort, "[") {
		close := strings.IndexByte(hostPort, ']')
		if close < 0 {
			return false
		}
		literal := hostPort[1:close]
		suffix := hostPort[close+1:]
		if suffix != "" {
			if suffix[0] != ':' || !allASCIIDigits(suffix[1:]) {
				return false
			}
		}
		return validJoiIPLiteral(literal)
	}
	host := hostPort
	if colon := strings.LastIndexByte(hostPort, ':'); colon >= 0 {
		host = hostPort[:colon]
		if !allASCIIDigits(hostPort[colon+1:]) {
			return false
		}
	}
	if host == "" || len(host) > 255 {
		return false
	}
	for _, r := range host {
		if !validJoiRegNameChar(r) {
			return false
		}
	}
	return true
}

func allASCIIDigits(value string) bool {
	for index := 0; index < len(value); index++ {
		if value[index] < '0' || value[index] > '9' {
			return false
		}
	}
	return true
}

func validJoiIPLiteral(value string) bool {
	if strings.ContainsRune(value, '%') {
		return false
	}
	if len(value) > 0 && value[0] == 'v' {
		dot := strings.IndexByte(value, '.')
		if dot < 2 {
			return false
		}
		for index := 1; index < dot; index++ {
			char := value[index]
			if !(char >= '0' && char <= '9' || char >= 'a' && char <= 'f' || char >= 'A' && char <= 'F') {
				return false
			}
		}
		tail := value[dot+1:]
		if tail == "" {
			return false
		}
		for _, r := range tail {
			if validJoiPchar(r) && r != '%' {
				continue
			}
			return false
		}
		return true
	}
	return strings.Contains(value, ":") && net.ParseIP(value) != nil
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
		if direct, ok := nested(root, group, key).([]string); ok {
			return append([]string(nil), direct...)
		}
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
