package contract

import "strings"

// RecordInput 描述业务领域提交的审计事件。
type RecordInput struct {
	ActorAdminID *string
	Action       string
	ResourceType string
	TargetID     *string
	// Details 是写入前会移除敏感字段的审计详情。
	Details map[string]any
	// Succeeded 为 nil 时按成功记录。
	Succeeded *bool
}

// Redact 删除名称包含 password、secret、token 或 privatekey 的字段，并返回新的详情副本。
func Redact(value map[string]any) map[string]any {
	if value == nil {
		return nil
	}
	result := make(map[string]any, len(value))
	for key, item := range value {
		lower := strings.ToLower(key)
		if strings.Contains(lower, "password") || strings.Contains(lower, "secret") || strings.Contains(lower, "token") || strings.Contains(lower, "privatekey") {
			continue
		}
		redacted := RedactValue(item)
		if redacted != nil {
			result[key] = redacted
		}
	}
	return result
}

// RedactValue 递归清理嵌套对象和数组中的敏感字段；清理后为空的对象返回 nil。
func RedactValue(value any) any {
	switch item := value.(type) {
	case map[string]any:
		redacted := Redact(item)
		if len(redacted) == 0 {
			return nil
		}
		return redacted
	case []any:
		result := make([]any, len(item))
		for i, value := range item {
			result[i] = RedactValue(value)
		}
		return result
	default:
		return value
	}
}
