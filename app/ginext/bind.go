// Package ginext adapts validated Gin requests to typed handlers.
package ginext

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"mime"
	"net/http"
	"reflect"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
	"github.com/nixwai/xy-go-gin-server/app/response"
)

// Wrap invokes a handler and translates its result into the API envelope.
func Wrap[O any](fn func(*gin.Context) (O, error)) gin.HandlerFunc {
	return func(c *gin.Context) {
		out, err := fn(c)
		if err != nil {
			response.Fail(c, err)
			return
		}
		response.OK(c, out)
	}
}

// WrapJSON validates a JSON DTO before invoking its handler.
func WrapJSON[Req, O any](fn func(*gin.Context, Req) (O, error)) gin.HandlerFunc {
	return Wrap(func(c *gin.Context) (O, error) {
		var in Req
		if err := JSON(c, &in); err != nil {
			var zero O
			return zero, err
		}
		return fn(c, in)
	})
}

// WrapQuery validates a query DTO before invoking its handler.
func WrapQuery[Req, O any](fn func(*gin.Context, Req) (O, error)) gin.HandlerFunc {
	return Wrap(func(c *gin.Context) (O, error) {
		var in Req
		if err := Query(c, &in); err != nil {
			var zero O
			return zero, err
		}
		return fn(c, in)
	})
}

// Time formats a timestamp as an ISO 8601 UTC string with millisecond precision.
func Time(t time.Time) string { return t.UTC().Format("2006-01-02T15:04:05.000Z") }

// JSON reads a DTO from the bounded JSON body and rejects fields absent from its schema.
func JSON(c *gin.Context, dst any) error {
	contentType, _, _ := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if contentType != "application/json" || c.Request.Body == nil {
		return bindJSON([]byte("{}"), dst)
	}
	body, err := io.ReadAll(c.Request.Body)
	if err != nil {
		return bodyError(err)
	}
	if len(body) == 0 {
		body = []byte("{}")
	}
	return bindJSON(body, dst)
}

func bindJSON(body []byte, dst any) error {
	if !json.Valid(body) {
		return badRequest()
	}
	typ := reflect.TypeOf(dst)
	if typ == nil || typ.Kind() != reflect.Pointer || reflect.ValueOf(dst).IsNil() {
		return errors.New("invalid DTO target")
	}
	parsed, err := parseJSONValue(body)
	if err != nil {
		return badRequest()
	}
	if provider, ok := dst.(SchemaProvider); ok {
		schema := provider.ValidationSchema()
		if parsed.kind == valueNull {
			if _, err := validateSchema(nil, schema); err != nil {
				return err
			}
			return nil
		}
		if parsed.kind != valueObject {
			if schemaHasRules(schema) {
				return badRequest()
			}
			return nil
		}
		values, err := validateSchema(parsed.object, schema)
		if err != nil {
			return err
		}
		if err := assignJSONFields(dst, values); err != nil {
			return badRequest()
		}
		return nil
	}
	if typ.Elem().Kind() == reflect.Struct && typ.Elem().NumField() == 0 {
		if parsed.kind == valueObject {
			_, err := validateSchema(parsed.object, Schema{})
			return err
		}
		return nil
	}
	if parsed.kind == valueNull {
		return nil
	}
	if parsed.kind != valueObject {
		return badRequest()
	}
	unknown := unexpectedJSONObject(body, typ.Elem())
	if len(unknown) != 0 {
		return fieldError(unknown)
	}
	if err := assignJSONFields(dst, parsed.object.values); err != nil {
		return badRequest()
	}
	return validate(dst)
}

// Query reads a DTO from the request query and rejects fields absent from its schema.
func Query(c *gin.Context, dst any) error {
	typ := reflect.TypeOf(dst)
	if typ == nil || typ.Kind() != reflect.Pointer || reflect.ValueOf(dst).IsNil() {
		return errors.New("invalid query target")
	}
	if provider, ok := dst.(SchemaProvider); ok {
		values, err := validateSchema(parseQueryObject(c.Request.URL.RawQuery), provider.ValidationSchema())
		if err != nil {
			return err
		}
		return bindQueryValues(dst, values)
	}
	fields := taggedFields(typ.Elem(), "form")
	nonEmptyFields := taggedNonEmptyFields(typ.Elem())
	var unknown []string
	for key, values := range c.Request.URL.Query() {
		field, ok := fields[key]
		if !ok {
			unknown = append(unknown, key)
			continue
		}
		if len(values) > 1 && indirect(field).Kind() != reflect.Slice && indirect(field).Kind() != reflect.Array {
			return badRequest()
		}
	}
	if len(unknown) != 0 {
		sort.Strings(unknown)
		return fieldError(unknown)
	}
	query := c.Request.URL.Query()
	for key, values := range query {
		field := fields[key]
		if _, required := nonEmptyFields[key]; required && len(values) == 1 && strings.TrimSpace(values[0]) == "" {
			return badRequest()
		}
		if indirect(field).Kind() == reflect.Bool {
			if len(values) != 1 || (values[0] != "true" && values[0] != "false") {
				return badRequest()
			}
		}
		switch key {
		case "page", "pageSize", "limit":
			if len(values) != 1 {
				return badRequest()
			}
			value, err := parseIntegerQuery(values[0])
			if err != nil || value < 1 || (key != "page" && value > 100) {
				return badRequest()
			}
		}
	}
	mappedQuery := make(map[string][]string, len(query))
	for key, values := range query {
		if (key == "page" || key == "pageSize" || key == "limit") && len(values) == 1 {
			value, err := parseIntegerQuery(values[0])
			if err != nil {
				return badRequest()
			}
			mappedQuery[key] = []string{strconv.Itoa(value)}
			continue
		}
		mappedQuery[key] = values
	}
	if err := binding.MapFormWithTag(dst, mappedQuery, "form"); err != nil {
		return badRequest()
	}
	return validate(dst)
}

func taggedNonEmptyFields(typ reflect.Type) map[string]struct{} {
	fields := make(map[string]struct{})
	typ = indirect(typ)
	if typ.Kind() != reflect.Struct {
		return fields
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		formName := strings.SplitN(field.Tag.Get("form"), ",", 2)[0]
		if formName == "-" {
			continue
		}
		if formName == "" && field.Anonymous && indirect(field.Type).Kind() == reflect.Struct {
			for name := range taggedNonEmptyFields(field.Type) {
				fields[name] = struct{}{}
			}
			continue
		}
		if formName == "" {
			formName = field.Name
		}
		if strings.Contains(field.Tag.Get("query"), "nonempty") {
			fields[formName] = struct{}{}
		}
	}
	return fields
}

func validate(dst any) error {
	if validator, ok := dst.(interface{ Validate() error }); ok {
		if err := validator.Validate(); err != nil {
			return err
		}
	}
	if err := binding.Validator.ValidateStruct(dst); err != nil {
		return badRequest()
	}
	return nil
}

func indirect(t reflect.Type) reflect.Type {
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	return t
}

func taggedFields(typ reflect.Type, tag string) map[string]reflect.Type {
	fields := make(map[string]reflect.Type)
	typ = indirect(typ)
	if typ.Kind() != reflect.Struct {
		return fields
	}
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		name := strings.SplitN(field.Tag.Get(tag), ",", 2)[0]
		if name == "-" {
			continue
		}
		if name == "" && field.Anonymous && indirect(field.Type).Kind() == reflect.Struct {
			for k, v := range taggedFields(field.Type, tag) {
				fields[k] = v
			}
			continue
		}
		if name == "" {
			name = field.Name
		}
		fields[name] = field.Type
	}
	return fields
}

func unexpectedJSON(raw json.RawMessage, typ reflect.Type) []string {
	typ = indirect(typ)
	raw = bytes.TrimSpace(raw)
	if len(raw) == 0 || bytes.Equal(raw, []byte("null")) {
		return nil
	}
	if reflect.PointerTo(typ).Implements(reflect.TypeOf((*json.Unmarshaler)(nil)).Elem()) {
		return nil
	}
	switch typ.Kind() {
	case reflect.Struct:
		return unexpectedJSONObject(raw, typ)
	case reflect.Slice, reflect.Array:
		if raw[0] != '[' {
			return nil
		}
		var elements []json.RawMessage
		if json.Unmarshal(raw, &elements) != nil {
			return nil
		}
		var fields []string
		for _, element := range elements {
			fields = append(fields, unexpectedJSON(element, typ.Elem())...)
		}
		return fields
	default:
		return nil
	}
}

func unexpectedJSONObject(raw json.RawMessage, typ reflect.Type) []string {
	if raw[0] != '{' {
		return nil
	}
	allowed := taggedFields(typ, "json")
	decoder := json.NewDecoder(bytes.NewReader(raw))
	if _, err := decoder.Token(); err != nil {
		return nil
	}
	var fields []string
	for decoder.More() {
		key, err := decoder.Token()
		if err != nil {
			break
		}
		name, ok := key.(string)
		if !ok {
			break
		}
		var value json.RawMessage
		if decoder.Decode(&value) != nil {
			break
		}
		if field, exists := allowed[name]; exists {
			fields = append(fields, unexpectedJSON(value, field)...)
		} else {
			fields = append(fields, name)
		}
	}
	return fields
}

func fieldError(fields []string) error {
	messages := make([]string, 0, len(fields))
	for _, field := range fields {
		messages = append(messages, "不允许提交字段："+field)
	}
	return response.New(response.CodeBadRequest, strings.Join(messages, "; "))
}

func badRequest() error { return response.New(response.CodeBadRequest, "请求参数错误") }

func bodyError(err error) error {
	var size *http.MaxBytesError
	if errors.As(err, &size) {
		return response.New(response.CodeBadRequest, "请求内容过大")
	}
	return badRequest()
}

func parseIntegerQuery(value string) (int, error) {
	value = strings.TrimSpace(value)
	if value == "" {
		return 0, errors.New("empty integer")
	}
	number, err := strconv.ParseFloat(value, 64)
	if err != nil || math.IsNaN(number) || math.IsInf(number, 0) || math.Trunc(number) != number || number < -2147483648 || number > 2147483647 {
		return 0, errors.New("invalid integer")
	}
	return int(number), nil
}
