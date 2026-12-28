package ginext

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"math"
	"math/big"
	"net/url"
	"reflect"
	"regexp"
	"strconv"
	"strings"

	"github.com/nixwai/xy-go-gin-server/app/response"
)

type valueKind uint8

const (
	valueMissing valueKind = iota
	valueNull
	valueString
	valueNumber
	valueBool
	valueArray
	valueObject
)

type value struct {
	kind    valueKind
	str     string
	num     float64
	numRaw  string
	boolean bool
	array   []value
	object  *orderedObject
}

type orderedObject struct {
	keys   []string
	values map[string]value
}

func newOrderedObject() *orderedObject {
	return &orderedObject{values: make(map[string]value)}
}

func (o *orderedObject) set(name string, item value) {
	if _, ok := o.values[name]; !ok {
		o.keys = append(o.keys, name)
	}
	o.values[name] = item
}

// OptionalMode 描述 DTO 字段是否允许省略或为 null。
type OptionalMode uint8

const (
	// RequiredValue 表示字段必须存在且不能为 null。
	RequiredValue OptionalMode = iota
	// OptionalValue 表示字段缺失或为 null 时跳过校验。
	OptionalValue
	// SkipIfMissingValue 表示仅当字段缺失时跳过校验。
	SkipIfMissingValue
	// SkipIfNullValue 表示仅当字段为 null 时跳过校验。
	SkipIfNullValue
)

// TransformKind 描述字段在进入校验前的类型转换方式。
type TransformKind uint8

const (
	// TransformNone 表示不进行字段值转换。
	TransformNone TransformKind = iota
	// TransformTrim 表示裁剪字符串首尾空白。
	TransformTrim
	// TransformNumber 表示按 JavaScript 数值规则转换字段值。
	TransformNumber
	// TransformBooleanString 表示将 "true" 或 "false" 字符串转换为布尔值。
	TransformBooleanString
)

type ruleKind uint8

const (
	ruleIsString ruleKind = iota
	ruleIsNotEmpty
	ruleIsBoolean
	ruleIsInt
	ruleMin
	ruleMax
	ruleMinLength
	ruleMaxLength
	ruleLength
	ruleMatches
	ruleIsBase64
	ruleIsURL
	ruleIsISO8601
	ruleIsArray
	ruleArrayNotEmpty
	ruleArrayUnique
	ruleIsStringEach
	ruleIsNotEmptyEach
)

// Rule 描述单条校验约束及其错误消息。
type Rule struct {
	kind    ruleKind
	message string
	min     float64
	max     float64
	minInt  int
	maxInt  int
	pattern *regexp.Regexp
	strict  bool
}

// Field 描述一个 DTO 字段、可选性、类型转换和校验规则。
type Field struct {
	// Name 是字段在请求中的键名。
	Name string
	// Optional 指定字段缺失或为 null 时的处理方式。
	Optional OptionalMode
	// Transform 指定校验前的类型转换方式。
	Transform TransformKind
	// Default 是字段缺失时使用的数值默认值。
	Default *float64
	// Rules 是按顺序执行的校验规则。
	Rules []Rule
}

// Schema 按顺序保存 DTO 字段校验定义。
type Schema struct {
	// Fields 按校验顺序保存字段定义。
	Fields []Field
}

// SchemaProvider 表示可提供 DTO 字段校验定义的请求类型。
type SchemaProvider interface {
	// ValidationSchema 返回请求 DTO 的字段校验定义。
	ValidationSchema() Schema
}

// RequiredField 创建要求字段存在且非 null 的字段规则。
func RequiredField(name string, rules ...Rule) Field {
	return Field{Name: name, Optional: RequiredValue, Rules: rules}
}

// OptionalField 创建允许字段缺失或为 null 并跳过校验的字段规则。
func OptionalField(name string, rules ...Rule) Field {
	return Field{Name: name, Optional: OptionalValue, Rules: rules}
}

// IfPresentField 创建仅在字段缺失时跳过校验的字段规则。
func IfPresentField(name string, rules ...Rule) Field {
	return Field{Name: name, Optional: SkipIfMissingValue, Rules: rules}
}

// IfNotNullField 创建仅在字段为 null 时跳过校验的字段规则。
func IfNotNullField(name string, rules ...Rule) Field {
	return Field{Name: name, Optional: SkipIfNullValue, Rules: rules}
}

// Trim 为字段启用字符串首尾空白裁剪。
func (f Field) Trim() Field { f.Transform = TransformTrim; return f }

// AsNumber 按 JavaScript 数值规则转换字段值后再校验。
func (f Field) AsNumber() Field { f.Transform = TransformNumber; return f }

// AsBooleanString 将字符串 "true" 或 "false" 转换为布尔值。
func (f Field) AsBooleanString() Field { f.Transform = TransformBooleanString; return f }

// WithDefaultNumber 为缺失字段设置数值默认值。
func (f Field) WithDefaultNumber(value float64) Field {
	f.Default = &value
	return f
}

// IsStringRule 创建字符串类型校验规则。
func IsStringRule(message string) Rule { return Rule{kind: ruleIsString, message: message} }

// IsNotEmptyRule 创建非空字符串校验规则。
func IsNotEmptyRule(message string) Rule { return Rule{kind: ruleIsNotEmpty, message: message} }

// IsBooleanRule 创建布尔类型校验规则。
func IsBooleanRule(message string) Rule { return Rule{kind: ruleIsBoolean, message: message} }

// IsIntRule 创建整数校验规则。
func IsIntRule(message string) Rule { return Rule{kind: ruleIsInt, message: message} }

// MinRule 创建不小于 value 的数值校验规则。
func MinRule(value float64, message string) Rule {
	return Rule{kind: ruleMin, min: value, message: message}
}

// MaxRule 创建不大于 value 的数值校验规则。
func MaxRule(value float64, message string) Rule {
	return Rule{kind: ruleMax, max: value, message: message}
}

// MinLengthRule 创建最小长度校验规则。
func MinLengthRule(value int, message string) Rule {
	return Rule{kind: ruleMinLength, minInt: value, message: message}
}

// MaxLengthRule 创建最大长度校验规则。
func MaxLengthRule(value int, message string) Rule {
	return Rule{kind: ruleMaxLength, maxInt: value, message: message}
}

// LengthRule 创建闭区间长度校验规则。
func LengthRule(min, max int, message string) Rule {
	return Rule{kind: ruleLength, minInt: min, maxInt: max, message: message}
}

// MatchesRule 创建必须匹配正则表达式的校验规则。
func MatchesRule(pattern *regexp.Regexp, message string) Rule {
	return Rule{kind: ruleMatches, pattern: pattern, message: message}
}

// IsBase64Rule 创建 Base64 格式校验规则。
func IsBase64Rule(message string) Rule { return Rule{kind: ruleIsBase64, message: message} }

// IsURLRule 创建仅接受 HTTP(S) 绝对 URL 的校验规则。
func IsURLRule(message string) Rule { return Rule{kind: ruleIsURL, message: message} }

// IsISO8601Rule 创建 ISO 8601 日期时间校验规则；strict 控制是否校验日历日期。
func IsISO8601Rule(strict bool, message string) Rule {
	return Rule{kind: ruleIsISO8601, strict: strict, message: message}
}

// IsArrayRule 创建数组类型校验规则。
func IsArrayRule(message string) Rule { return Rule{kind: ruleIsArray, message: message} }

// ArrayNotEmptyRule 创建非空数组校验规则。
func ArrayNotEmptyRule(message string) Rule { return Rule{kind: ruleArrayNotEmpty, message: message} }

// ArrayUniqueRule 创建数组元素唯一校验规则。
func ArrayUniqueRule(message string) Rule { return Rule{kind: ruleArrayUnique, message: message} }

// IsStringEachRule 创建要求数组每个元素均为字符串的校验规则。
func IsStringEachRule(message string) Rule { return Rule{kind: ruleIsStringEach, message: message} }

// IsNotEmptyEachRule 创建要求数组每个元素均非空的校验规则。
func IsNotEmptyEachRule(message string) Rule { return Rule{kind: ruleIsNotEmptyEach, message: message} }

// PageFields 返回分页查询字段及其默认值和校验规则。
func PageFields() []Field {
	return []Field{
		OptionalField("page", MinRule(1, "页码不能小于1"), IsIntRule("页码必须是整数")).AsNumber().WithDefaultNumber(1),
		OptionalField("pageSize", MaxRule(100, "每页条数不能大于100"), MinRule(1, "每页条数不能小于1"), IsIntRule("每页条数必须是整数")).AsNumber().WithDefaultNumber(20),
	}
}

// CursorFields 返回游标分页查询字段及其默认值和校验规则。
func CursorFields() []Field {
	return []Field{
		OptionalField("limit", MaxRule(100, "每页条数不能大于100"), MinRule(1, "每页条数不能小于1"), IsIntRule("每页条数必须是整数")).AsNumber().WithDefaultNumber(20),
		OptionalField("cursor", IsStringRule("游标必须是字符串")),
	}
}

func parseJSONValue(raw []byte) (value, error) {
	if !json.Valid(raw) {
		return value{}, errors.New("invalid json")
	}
	decoder := json.NewDecoder(bytes.NewReader(raw))
	decoder.UseNumber()
	parsed, err := decodeJSONValue(decoder)
	if err != nil {
		return value{}, err
	}
	if _, err := decoder.Token(); !errors.Is(err, io.EOF) {
		return value{}, errors.New("trailing json")
	}
	return parsed, nil
}

func decodeJSONValue(decoder *json.Decoder) (value, error) {
	token, err := decoder.Token()
	if err != nil {
		return value{}, err
	}
	switch item := token.(type) {
	case nil:
		return value{kind: valueNull}, nil
	case string:
		return value{kind: valueString, str: item}, nil
	case bool:
		return value{kind: valueBool, boolean: item}, nil
	case json.Number:
		raw := item.String()
		number, err := strconv.ParseFloat(raw, 64)
		if err != nil && !errors.Is(err, strconv.ErrRange) {
			return value{}, err
		}
		return value{kind: valueNumber, num: number, numRaw: raw}, nil
	case json.Delim:
		switch item {
		case '{':
			object := newOrderedObject()
			for decoder.More() {
				keyToken, err := decoder.Token()
				if err != nil {
					return value{}, err
				}
				key, ok := keyToken.(string)
				if !ok {
					return value{}, errors.New("invalid object key")
				}
				child, err := decodeJSONValue(decoder)
				if err != nil {
					return value{}, err
				}
				object.set(key, child)
			}
			if _, err := decoder.Token(); err != nil {
				return value{}, err
			}
			return value{kind: valueObject, object: object}, nil
		case '[':
			items := make([]value, 0)
			for decoder.More() {
				child, err := decodeJSONValue(decoder)
				if err != nil {
					return value{}, err
				}
				items = append(items, child)
			}
			if _, err := decoder.Token(); err != nil {
				return value{}, err
			}
			return value{kind: valueArray, array: items}, nil
		}
	}
	return value{}, errors.New("unsupported json token")
}

func parseQueryObject(rawQuery string) *orderedObject {
	object := newOrderedObject()
	if rawQuery == "" {
		return object
	}
	for _, segment := range strings.Split(rawQuery, "&") {
		if segment == "" {
			continue
		}
		keyPart, valuePart, found := strings.Cut(segment, "=")
		if !found {
			valuePart = ""
		}
		key, err := url.QueryUnescape(keyPart)
		if err != nil {
			key = keyPart
		}
		decoded, err := url.QueryUnescape(valuePart)
		if err != nil {
			decoded = valuePart
		}
		item := value{kind: valueString, str: decoded}
		if existing, ok := object.values[key]; ok {
			if existing.kind == valueArray {
				existing.array = append(existing.array, item)
				object.values[key] = existing
				continue
			}
			object.set(key, value{kind: valueArray, array: []value{existing, item}})
			continue
		}
		object.set(key, item)
	}
	return object
}

func validateSchema(object *orderedObject, schema Schema) (map[string]value, error) {
	messages := make([]string, 0)
	known := make(map[string]struct{}, len(schema.Fields))
	for _, field := range schema.Fields {
		known[field.Name] = struct{}{}
	}
	if object != nil {
		for _, key := range object.keys {
			if _, ok := known[key]; !ok {
				messages = append(messages, "不允许提交字段："+key)
			}
		}
	}
	transformed := make(map[string]value, len(schema.Fields))
	for _, field := range schema.Fields {
		item := value{kind: valueMissing}
		present := false
		if object != nil {
			if found, ok := object.values[field.Name]; ok {
				item = found
				present = true
			}
		}
		if !present && field.Default != nil {
			item = value{kind: valueNumber, num: *field.Default}
			present = true
		}
		if !present {
			if field.Optional == OptionalValue || field.Optional == SkipIfMissingValue {
				continue
			}
			item = value{kind: valueMissing}
		} else if item.kind == valueNull && (field.Optional == OptionalValue || field.Optional == SkipIfNullValue) {
			transformed[field.Name] = item
			continue
		}
		item = applyTransform(item, field.Transform)
		if present {
			transformed[field.Name] = item
		}
		for _, rule := range field.Rules {
			if !rulePasses(item, rule) {
				messages = append(messages, rule.message)
			}
		}
	}
	if len(messages) > 0 {
		return nil, response.New(response.CodeBadRequest, strings.Join(messages, "; "))
	}
	return transformed, nil
}

func applyTransform(item value, transform TransformKind) value {
	switch transform {
	case TransformTrim:
		if item.kind == valueString {
			item.str = jsTrim(item.str)
		}
	case TransformNumber:
		switch item.kind {
		case valueString:
			item = value{kind: valueNumber, num: jsNumberString(item.str)}
		case valueArray:
			items := make([]value, len(item.array))
			for i, child := range item.array {
				items[i] = transformNumberValue(child)
			}
			item.array = items
		case valueBool:
			if item.boolean {
				item = value{kind: valueNumber, num: 1}
			} else {
				item = value{kind: valueNumber, num: 0}
			}
		case valueObject:
			item = value{kind: valueNumber, num: math.NaN()}
		}
	case TransformBooleanString:
		if item.kind == valueString {
			if item.str == "true" {
				item = value{kind: valueBool, boolean: true}
			} else if item.str == "false" {
				item = value{kind: valueBool, boolean: false}
			}
		}
	}
	return item
}

func transformNumberValue(item value) value {
	switch item.kind {
	case valueString:
		return value{kind: valueNumber, num: jsNumberString(item.str)}
	case valueNumber:
		return item
	case valueBool:
		if item.boolean {
			return value{kind: valueNumber, num: 1}
		}
		return value{kind: valueNumber, num: 0}
	case valueNull:
		return value{kind: valueNumber, num: 0}
	case valueObject:
		return value{kind: valueNumber, num: math.NaN()}
	case valueArray:
		items := make([]value, len(item.array))
		for i, child := range item.array {
			items[i] = transformNumberValue(child)
		}
		return value{kind: valueArray, array: items}
	default:
		return item
	}
}

func rulePasses(item value, rule Rule) bool {
	switch rule.kind {
	case ruleIsString:
		return item.kind == valueString
	case ruleIsNotEmpty:
		return !(item.kind == valueMissing || item.kind == valueNull || (item.kind == valueString && item.str == ""))
	case ruleIsBoolean:
		return item.kind == valueBool
	case ruleIsInt:
		return item.kind == valueNumber && !math.IsNaN(item.num) && !math.IsInf(item.num, 0) && math.Trunc(item.num) == item.num
	case ruleMin:
		return item.kind == valueNumber && !math.IsNaN(item.num) && item.num >= rule.min
	case ruleMax:
		return item.kind == valueNumber && !math.IsNaN(item.num) && item.num <= rule.max
	case ruleMinLength:
		return item.kind == valueString && jsStringLength(item.str) >= rule.minInt
	case ruleMaxLength:
		return item.kind == valueString && jsStringLength(item.str) <= rule.maxInt
	case ruleLength:
		return item.kind == valueString && jsStringLength(item.str) >= rule.minInt && jsStringLength(item.str) <= rule.maxInt
	case ruleMatches:
		return item.kind == valueString && rule.pattern != nil && rule.pattern.MatchString(item.str)
	case ruleIsBase64:
		return item.kind == valueString && isValidatorBase64(item.str)
	case ruleIsURL:
		return item.kind == valueString && isValidatorURL(item.str)
	case ruleIsISO8601:
		return item.kind == valueString && ValidateISO8601(item.str, rule.strict)
	case ruleIsArray:
		return item.kind == valueArray
	case ruleArrayNotEmpty:
		return item.kind == valueArray && len(item.array) > 0
	case ruleArrayUnique:
		return item.kind == valueArray && arrayUnique(item.array)
	case ruleIsStringEach:
		return eachPasses(item, ruleIsString)
	case ruleIsNotEmptyEach:
		return eachPasses(item, ruleIsNotEmpty)
	default:
		return true
	}
}

func eachPasses(item value, kind ruleKind) bool {
	if item.kind == valueArray {
		for _, child := range item.array {
			if !rulePasses(child, Rule{kind: kind}) {
				return false
			}
		}
		return true
	}
	return rulePasses(item, Rule{kind: kind})
}

func arrayUnique(items []value) bool {
	for i := 0; i < len(items); i++ {
		for j := i + 1; j < len(items); j++ {
			if strictEqual(items[i], items[j]) {
				return false
			}
		}
	}
	return true
}

func strictEqual(left, right value) bool {
	if left.kind != right.kind {
		return false
	}
	switch left.kind {
	case valueNull, valueMissing:
		return true
	case valueString:
		return left.str == right.str
	case valueNumber:
		return left.num == right.num
	case valueBool:
		return left.boolean == right.boolean
	default:
		return false
	}
}

func isValidatorBase64(value string) bool {
	if value == "" {
		return true
	}
	if len(value)%4 != 0 {
		return false
	}
	equals := 0
	for _, char := range value {
		switch {
		case char >= 'A' && char <= 'Z', char >= 'a' && char <= 'z', char >= '0' && char <= '9', char == '+', char == '/':
			if equals > 0 {
				return false
			}
		case char == '=':
			equals++
			if equals > 2 {
				return false
			}
		default:
			return false
		}
	}
	return true
}

func jsTrim(value string) string {
	return strings.TrimFunc(value, isJSWhitespaceRune)
}

// JSTrim 按 JavaScript String.prototype.trim 的 Unicode 空白集合裁剪字符串。
func JSTrim(value string) string { return jsTrim(value) }

var jsDecimalPattern = regexp.MustCompile(`^[+-]?(?:\d+\.?\d*|\.\d+)(?:[eE][+-]?\d+)?$`)

func jsNumberString(value string) float64 {
	value = jsTrim(value)
	if value == "" {
		return 0
	}
	switch value {
	case "Infinity", "+Infinity":
		return math.Inf(1)
	case "-Infinity":
		return math.Inf(-1)
	}
	lower := strings.ToLower(value)
	if strings.HasPrefix(lower, "0x") || strings.HasPrefix(lower, "0b") || strings.HasPrefix(lower, "0o") {
		base := 16
		if strings.HasPrefix(lower, "0b") {
			base = 2
		} else if strings.HasPrefix(lower, "0o") {
			base = 8
		}
		digits := value[2:]
		if digits == "" {
			return math.NaN()
		}
		for _, char := range digits {
			valid := char >= '0' && char <= '9'
			if base == 16 {
				valid = valid || char >= 'a' && char <= 'f' || char >= 'A' && char <= 'F'
			} else if base == 8 {
				valid = char >= '0' && char <= '7'
			} else if base == 2 {
				valid = char == '0' || char == '1'
			}
			if !valid {
				return math.NaN()
			}
		}
		integer, ok := new(big.Int).SetString(digits, base)
		if !ok {
			return math.NaN()
		}
		number, _ := new(big.Float).SetInt(integer).Float64()
		return number
	}
	if !jsDecimalPattern.MatchString(value) {
		return math.NaN()
	}
	number, err := strconv.ParseFloat(value, 64)
	if err != nil {
		if errors.Is(err, strconv.ErrRange) {
			return number
		}
		return math.NaN()
	}
	return number
}

// StringLength 按 Unicode 码点计数，仅紧跟在非变体选择符后的 U+FE0E/U+FE0F 不增加长度；结果不同于 UTF16Length 返回的 UTF-16 码元数，也不同于按字节计的长度。
func StringLength(value string) int { return jsStringLength(value) }

func jsStringLength(value string) int {
	length := 0
	hasPrevious := false
	previousVariation := false
	for _, r := range value {
		variation := r == '\uFE0E' || r == '\uFE0F'
		units := 1
		if r > 0xFFFF {
			units = 2
		}
		length += units
		if units == 2 {
			length--
		}
		if variation && hasPrevious && !previousVariation {
			length--
		}
		hasPrevious = true
		previousVariation = variation
	}
	return length
}

func schemaHasRules(schema Schema) bool {
	for _, field := range schema.Fields {
		if len(field.Rules) > 0 {
			return true
		}
	}
	return false
}

func assignJSONFields(dst any, values map[string]value) error {
	target := reflect.ValueOf(dst)
	if target.Kind() != reflect.Pointer || target.IsNil() || target.Elem().Kind() != reflect.Struct {
		return errors.New("invalid JSON target")
	}
	return assignJSONStruct(target.Elem(), values)
}

func assignJSONStruct(target reflect.Value, values map[string]value) error {
	typ := target.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		tag := strings.SplitN(field.Tag.Get("json"), ",", 2)[0]
		if tag == "-" {
			continue
		}
		if tag == "" && field.Anonymous && indirect(field.Type).Kind() == reflect.Struct {
			if err := assignJSONStruct(target.Field(i), values); err != nil {
				return err
			}
			continue
		}
		if tag == "" {
			tag = field.Name
		}
		item, ok := values[tag]
		if !ok {
			continue
		}
		if err := assignJSONValue(target.Field(i), item); err != nil {
			return err
		}
	}
	return nil
}

func assignJSONValue(target reflect.Value, item value) error {
	if !target.CanSet() {
		return nil
	}
	if target.CanAddr() {
		switch value := target.Addr().Interface().(type) {
		case *NullableString:
			if item.kind == valueNull {
				value.Set = true
				value.Value = nil
				return nil
			}
			if item.kind != valueString {
				return errors.New("nullable string type mismatch")
			}
			text := item.str
			value.Set = true
			value.Value = &text
			return nil
		case *NullableBool:
			if item.kind == valueNull {
				value.Set = true
				value.Value = nil
				return nil
			}
			if item.kind != valueBool {
				return errors.New("nullable bool type mismatch")
			}
			boolean := item.boolean
			value.Set = true
			value.Value = &boolean
			return nil
		case *NullableInt:
			if item.kind == valueNull {
				value.Set = true
				value.Value = nil
				return nil
			}
			number, err := jsonNumberToInt(item, strconv.IntSize)
			if err != nil {
				return err
			}
			integer := int(number)
			value.Set = true
			value.Value = &integer
			return nil
		}
	}
	if target.Kind() == reflect.Pointer {
		if item.kind == valueNull {
			target.SetZero()
			return nil
		}
		if target.IsNil() {
			target.Set(reflect.New(target.Type().Elem()))
		}
		return assignJSONValue(target.Elem(), item)
	}
	if target.CanAddr() {
		if unmarshaler, ok := target.Addr().Interface().(json.Unmarshaler); ok {
			raw, err := valueJSONRaw(item)
			if err != nil {
				return err
			}
			return unmarshaler.UnmarshalJSON(raw)
		}
	}
	if item.kind == valueNull {
		switch target.Kind() {
		case reflect.Slice, reflect.Map, reflect.Interface:
			target.SetZero()
		}
		return nil
	}
	switch target.Kind() {
	case reflect.Struct:
		if item.kind != valueObject {
			return errors.New("JSON object type mismatch")
		}
		return assignJSONStruct(target, item.object.values)
	case reflect.Slice:
		if item.kind != valueArray {
			return errors.New("JSON array type mismatch")
		}
		result := reflect.MakeSlice(target.Type(), len(item.array), len(item.array))
		for i := range item.array {
			if err := assignJSONValue(result.Index(i), item.array[i]); err != nil {
				return err
			}
		}
		target.Set(result)
		return nil
	case reflect.String:
		if item.kind != valueString {
			return errors.New("JSON string type mismatch")
		}
		target.SetString(item.str)
		return nil
	case reflect.Bool:
		if item.kind != valueBool {
			return errors.New("JSON bool type mismatch")
		}
		target.SetBool(item.boolean)
		return nil
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		number, err := jsonNumberToInt(item, target.Type().Bits())
		if err != nil {
			return err
		}
		target.SetInt(number)
		return nil
	case reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64:
		number, err := jsonNumberToUint(item, target.Type().Bits())
		if err != nil {
			return err
		}
		target.SetUint(number)
		return nil
	case reflect.Interface:
		target.Set(reflect.ValueOf(item.generic()))
		return nil
	default:
		return errors.New("unsupported JSON field type")
	}
}

func jsonNumberToInt(item value, bits int) (int64, error) {
	if item.kind != valueNumber || math.IsNaN(item.num) || math.IsInf(item.num, 0) || math.Trunc(item.num) != item.num {
		return 0, errors.New("JSON number is not an integer")
	}
	if bits == 0 {
		bits = strconv.IntSize
	}
	if bits < 64 {
		min := -math.Pow(2, float64(bits-1))
		max := math.Pow(2, float64(bits-1)) - 1
		if item.num < min || item.num > max {
			return 0, errors.New("JSON integer out of range")
		}
	} else if item.num < -9223372036854775808 || item.num >= 9223372036854775808 {
		return 0, errors.New("JSON integer out of range")
	}
	return int64(item.num), nil
}

func jsonNumberToUint(item value, bits int) (uint64, error) {
	if item.kind != valueNumber || math.IsNaN(item.num) || math.IsInf(item.num, 0) || math.Trunc(item.num) != item.num || item.num < 0 {
		return 0, errors.New("JSON number is not an unsigned integer")
	}
	if bits == 0 {
		bits = strconv.IntSize
	}
	if bits < 64 {
		max := math.Pow(2, float64(bits)) - 1
		if item.num > max {
			return 0, errors.New("JSON unsigned integer out of range")
		}
	} else if item.num >= 18446744073709551616 {
		return 0, errors.New("JSON unsigned integer out of range")
	}
	return uint64(item.num), nil
}

func valueJSONRaw(item value) ([]byte, error) {
	switch item.kind {
	case valueMissing, valueNull:
		return []byte("null"), nil
	case valueString:
		return json.Marshal(item.str)
	case valueNumber:
		if item.numRaw != "" {
			return []byte(item.numRaw), nil
		}
		return []byte(strconv.FormatFloat(item.num, 'g', -1, 64)), nil
	case valueBool:
		if item.boolean {
			return []byte("true"), nil
		}
		return []byte("false"), nil
	case valueArray:
		raw := make([]json.RawMessage, len(item.array))
		for i := range item.array {
			value, err := valueJSONRaw(item.array[i])
			if err != nil {
				return nil, err
			}
			raw[i] = value
		}
		return json.Marshal(raw)
	case valueObject:
		raw := make(map[string]json.RawMessage, len(item.object.values))
		for key, child := range item.object.values {
			value, err := valueJSONRaw(child)
			if err != nil {
				return nil, err
			}
			raw[key] = value
		}
		return json.Marshal(raw)
	default:
		return nil, errors.New("unsupported JSON value")
	}
}

func (v value) generic() any {
	switch v.kind {
	case valueNull, valueMissing:
		return nil
	case valueString:
		return v.str
	case valueNumber:
		return v.num
	case valueBool:
		return v.boolean
	case valueArray:
		result := make([]any, len(v.array))
		for i := range v.array {
			result[i] = v.array[i].generic()
		}
		return result
	case valueObject:
		result := make(map[string]any, len(v.object.values))
		for key, child := range v.object.values {
			result[key] = child.generic()
		}
		return result
	default:
		return nil
	}
}

// UTF16Length 返回字符串按 JavaScript String.length 计算的 UTF-16 码元数量。
func UTF16Length(value string) int {
	length := 0
	for _, r := range value {
		if r > 0xFFFF {
			length += 2
		} else {
			length++
		}
	}
	return length
}

// TruncateUTF16 将字符串截断到至多 max 个 UTF-16 码元；若边界落在补充平面字符上，则写入 U+FFFD。
func TruncateUTF16(value string, max int) string {
	if max <= 0 {
		return ""
	}
	if UTF16Length(value) <= max {
		return value
	}
	units := 0
	var builder strings.Builder
	for _, r := range value {
		width := 1
		if r > 0xFFFF {
			width = 2
		}
		if units+width > max {
			if units < max {
				builder.WriteRune('\uFFFD')
			}
			break
		}
		builder.WriteRune(r)
		units += width
	}
	return builder.String()
}

func bindQueryValues(dst any, values map[string]value) error {
	target := reflect.ValueOf(dst)
	if target.Kind() != reflect.Pointer || target.IsNil() || target.Elem().Kind() != reflect.Struct {
		return errors.New("invalid query target")
	}
	fields := make(map[string]reflect.Value)
	collectQueryFields(target.Elem(), fields)
	for name, item := range values {
		field, ok := fields[name]
		if !ok || !field.CanSet() {
			continue
		}
		if err := assignQueryValue(field, item); err != nil {
			return err
		}
	}
	return nil
}

func collectQueryFields(target reflect.Value, fields map[string]reflect.Value) {
	typ := target.Type()
	for i := 0; i < typ.NumField(); i++ {
		field := typ.Field(i)
		if !field.IsExported() {
			continue
		}
		tag := strings.SplitN(field.Tag.Get("form"), ",", 2)[0]
		if tag == "-" {
			continue
		}
		if tag == "" && field.Anonymous && indirect(field.Type).Kind() == reflect.Struct {
			collectQueryFields(target.Field(i), fields)
			continue
		}
		if tag == "" {
			tag = field.Name
		}
		fields[tag] = target.Field(i)
	}
}

func assignQueryValue(target reflect.Value, item value) error {
	if target.Type() == reflect.TypeOf(NullableString{}) {
		if item.kind == valueString {
			text := item.str
			target.Set(reflect.ValueOf(NullableString{Set: true, Value: &text}))
		} else if item.kind == valueNull {
			target.Set(reflect.ValueOf(NullableString{Set: true}))
		}
		return nil
	}
	if target.Type() == reflect.TypeOf(NullableInt{}) {
		if item.kind == valueNumber {
			integer := int(item.num)
			target.Set(reflect.ValueOf(NullableInt{Set: true, Value: &integer}))
		} else if item.kind == valueNull {
			target.Set(reflect.ValueOf(NullableInt{Set: true}))
		}
		return nil
	}
	switch target.Kind() {
	case reflect.String:
		if item.kind != valueString {
			return errors.New("query string type mismatch")
		}
		target.SetString(item.str)
	case reflect.Int:
		if item.kind != valueNumber {
			return errors.New("query integer type mismatch")
		}
		target.SetInt(int64(item.num))
	case reflect.Bool:
		if item.kind != valueBool {
			return errors.New("query boolean type mismatch")
		}
		target.SetBool(item.boolean)
	case reflect.Pointer:
		if item.kind == valueNull {
			target.SetZero()
			return nil
		}
		pointer := reflect.New(target.Type().Elem())
		if err := assignQueryValue(pointer.Elem(), item); err != nil {
			return err
		}
		target.Set(pointer)
	default:
		return errors.New("unsupported query field type")
	}
	return nil
}
