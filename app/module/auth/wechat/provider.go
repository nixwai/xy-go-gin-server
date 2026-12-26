package wechat

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/nixwai/xy-go-gin-server/app/module/auth/contract"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// WechatOptions configures the jscode2session exchange without reading process environment values.
type WechatOptions struct {
	AppID     string
	AppSecret string
	Endpoint  string
	Client    *http.Client
	Timeout   time.Duration
}

// HTTPWechatProvider exchanges a WeChat mini-program code through an injected HTTP client.
type HTTPWechatProvider struct {
	appID     string
	appSecret string
	endpoint  string
	client    *http.Client
	timeout   time.Duration
}

// NewHTTPWechatProvider constructs a provider from explicit configuration.
func NewHTTPWechatProvider(options WechatOptions) (*HTTPWechatProvider, error) {
	if strings.TrimSpace(options.AppID) == "" || strings.TrimSpace(options.AppSecret) == "" {
		return nil, errors.New("微信登录配置不完整")
	}
	if options.Endpoint == "" {
		options.Endpoint = "https://api.weixin.qq.com/sns/jscode2session"
	}
	if options.Client == nil {
		options.Client = &http.Client{}
	}
	if options.Timeout <= 0 {
		options.Timeout = 5 * time.Second
	}
	return &HTTPWechatProvider{appID: options.AppID, appSecret: options.AppSecret, endpoint: options.Endpoint, client: options.Client, timeout: options.Timeout}, nil
}

// ExchangeCode exchanges one login code and does not expose session_key to callers.
func (p *HTTPWechatProvider) ExchangeCode(ctx context.Context, code string) (contract.WechatIdentity, error) {
	if p == nil || p.client == nil {
		return contract.WechatIdentity{}, errors.New("微信登录未配置")
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return contract.WechatIdentity{}, response.New(response.CodeUnauthorized, "微信登录凭证无效")
	}
	query := url.Values{"appid": {p.appID}, "secret": {p.appSecret}, "js_code": {code}, "grant_type": {"authorization_code"}}
	requestCtx, cancel := context.WithTimeout(ctx, p.timeout)
	defer cancel()
	request, err := http.NewRequestWithContext(requestCtx, http.MethodGet, p.endpoint+"?"+query.Encode(), nil)
	if err != nil {
		return contract.WechatIdentity{}, errors.New("微信登录请求创建失败")
	}
	result, err := p.client.Do(request)
	if err != nil {
		return contract.WechatIdentity{}, errors.New("微信登录服务暂不可用")
	}
	defer result.Body.Close()
	if result.StatusCode < 200 || result.StatusCode >= 300 {
		return contract.WechatIdentity{}, errors.New("微信登录服务暂不可用")
	}
	var decoded any
	if err := json.NewDecoder(result.Body).Decode(&decoded); err != nil {
		return contract.WechatIdentity{}, errors.New("微信登录服务返回数据无效")
	}
	payload, ok := decoded.(map[string]any)
	if !ok {
		return contract.WechatIdentity{}, response.New(response.CodeUnauthorized, "微信登录凭证无效")
	}
	openID, ok := wechatStringField(payload, "openid")
	if !ok {
		return contract.WechatIdentity{}, response.New(response.CodeUnauthorized, "微信登录凭证无效")
	}
	unionID, ok := wechatStringField(payload, "unionid")
	if !ok {
		return contract.WechatIdentity{}, response.New(response.CodeUnauthorized, "微信登录凭证无效")
	}
	if value, exists := payload["errcode"]; exists {
		code, valid := value.(float64)
		if !valid || code != 0 {
			return contract.WechatIdentity{}, response.New(response.CodeUnauthorized, "微信登录凭证无效")
		}
	}
	if openID == "" {
		return contract.WechatIdentity{}, errors.New("微信登录服务返回数据无效")
	}
	return contract.WechatIdentity{OpenID: openID, UnionID: unionID}, nil
}

func wechatStringField(payload map[string]any, key string) (string, bool) {
	value, exists := payload[key]
	if !exists {
		return "", true
	}
	text, ok := value.(string)
	return text, ok
}
