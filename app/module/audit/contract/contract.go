package contract

import "strings"

// RecordInput describes an audit event supplied by a domain consumer.
type RecordInput struct {
	ActorAdminID *string
	Action       string
	ResourceType string
	TargetID     *string
	Details      map[string]any
	Succeeded    *bool
}

// Redact removes sensitive fields from audit details before persistence.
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

// RedactValue recursively removes sensitive nested fields from an audit value.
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
