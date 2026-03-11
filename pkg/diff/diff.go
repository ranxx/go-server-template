package diff

import (
	"encoding/json"
	"fmt"
	"reflect"
	"strings"

	"github.com/ranxx/go-server-template/pkg/utils"
)

// Differ 差异计算接口
type Differ interface {
	// GetFieldHash 获取字段哈希映射
	GetFieldHash() map[string]string
	// SetFieldHash 设置字段哈希映射
	SetFieldHash(hash map[string]string)
}

// Calculator 差异计算器
type Calculator struct {
	maxDepth int
	tagName  string
}

// NewCalculator 创建新的差异计算器
func NewCalculator() *Calculator {
	return &Calculator{
		maxDepth: 10,
		tagName:  "gorm", // 默认使用 gorm 标签，也可以是 bson、json 等
	}
}

// WithMaxDepth 设置最大递归深度
func (c *Calculator) WithMaxDepth(depth int) *Calculator {
	c.maxDepth = depth
	return c
}

// WithTagName 设置标签名称
func (c *Calculator) WithTagName(tagName string) *Calculator {
	c.tagName = tagName
	return c
}

// calculateMapHash 计算 map 的确定性哈希值
func (c *Calculator) calculateMapHash(mapValue reflect.Value) string {
	return c.calculateMapHashWithDepth(mapValue, 0)
}

// calculateMapHashWithDepth 计算 map 的确定性哈希值（带深度限制）
func (c *Calculator) calculateMapHashWithDepth(mapValue reflect.Value, depth int) string {
	if depth > c.maxDepth {
		return "max_depth_exceeded"
	}

	if mapValue.IsNil() {
		return "nil"
	}

	keys := mapValue.MapKeys()
	if len(keys) == 0 {
		return "empty"
	}

	// 将键转换为字符串并排序，确保顺序一致
	keyStrs := make([]string, len(keys))
	for i, key := range keys {
		keyStrs[i] = fmt.Sprintf("%v", key.Interface())
	}

	// 对键进行排序
	for i := 0; i < len(keyStrs)-1; i++ {
		for j := i + 1; j < len(keyStrs); j++ {
			if keyStrs[i] > keyStrs[j] {
				keyStrs[i], keyStrs[j] = keyStrs[j], keyStrs[i]
				keys[i], keys[j] = keys[j], keys[i]
			}
		}
	}

	// 按排序后的键顺序构建哈希字符串
	var hashParts []string
	for i, keyStr := range keyStrs {
		value := mapValue.MapIndex(keys[i])
		valueStr := c.calculateValueHashWithDepth(value, depth+1)
		hashParts = append(hashParts, fmt.Sprintf("%s:%s", keyStr, valueStr))
	}

	return fmt.Sprintf("map{%s}", strings.Join(hashParts, ","))
}

// calculateValueHash 计算值的哈希字符串
func (c *Calculator) calculateValueHash(value reflect.Value) string {
	return c.calculateValueHashWithDepth(value, 0)
}

// calculateValueHashWithDepth 计算值的哈希字符串（带深度限制）
func (c *Calculator) calculateValueHashWithDepth(value reflect.Value, depth int) string {
	if depth > c.maxDepth {
		return "max_depth_exceeded"
	}

	switch value.Kind() {
	case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
		reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
		reflect.Float32, reflect.Float64, reflect.String:
		return fmt.Sprintf("%v", value.Interface())
	case reflect.Map:
		// 递归处理嵌套的 map
		return c.calculateMapHashWithDepth(value, depth)
	case reflect.Slice, reflect.Array:
		var parts []string
		for i := 0; i < value.Len(); i++ {
			elem := value.Index(i)
			parts = append(parts, c.calculateValueHashWithDepth(elem, depth+1))
		}
		return fmt.Sprintf("[%s]", strings.Join(parts, ","))
	case reflect.Ptr:
		if value.IsNil() {
			return "nil"
		}
		return c.calculateValueHashWithDepth(value.Elem(), depth+1)
	case reflect.Struct:
		// 对于结构体，按字段名排序计算哈希
		valueType := value.Type()
		var parts []string
		for i := 0; i < value.NumField(); i++ {
			field := valueType.Field(i)
			fieldValue := value.Field(i)
			if field.IsExported() { // 只处理导出的字段
				fieldHash := c.calculateValueHashWithDepth(fieldValue, depth+1)
				parts = append(parts, fmt.Sprintf("%s:%s", field.Name, fieldHash))
			}
		}
		return fmt.Sprintf("struct{%s}", strings.Join(parts, ","))
	default:
		// 对于其他复杂类型，使用 JSON 序列化作为后备方案
		jsonBytes, err := json.Marshal(value.Interface())
		if err != nil {
			return fmt.Sprintf("error:%v", err)
		}
		return string(jsonBytes)
	}
}

// RefreshHash 刷新对象的字段哈希值
func (c *Calculator) RefreshHash(obj interface{}) map[string]string {
	fieldHash := make(map[string]string)

	t := reflect.TypeOf(obj)
	v := reflect.ValueOf(obj)

	// 如果是指针，获取指向的元素
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
		v = v.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// 跳过 FieldHash 字段本身
		if field.Name == "FieldHash" {
			continue
		}

		// 获取指定标签，如果没有或者是 "-" 则跳过
		tag := field.Tag.Get(c.tagName)
		if tag == "" || tag == "-" {
			continue
		}

		// 解析标签，去掉额外的选项
		fieldName := c.parseTag(tag)
		if fieldName == "" {
			continue
		}

		// 为所有字段都计算哈希值，包括零值
		var hashStr string
		switch value.Kind() {
		case reflect.Bool, reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64,
			reflect.Uint, reflect.Uint8, reflect.Uint16, reflect.Uint32, reflect.Uint64,
			reflect.Float32, reflect.Float64, reflect.String:
			hashStr = fmt.Sprintf("%v", value.Interface())
		case reflect.Map:
			// 对于 map 类型，需要确保顺序一致的哈希计算
			hashStr = c.calculateMapHash(value)
		default:
			// 对于其他复杂类型（可能包含嵌套的 map），使用我们的确定性哈希计算
			hashStr = c.calculateValueHash(value)
		}
		if hashStr != "" {
			fieldHash[fieldName] = utils.Hash(hashStr)
		}
	}

	return fieldHash
}

// parseTag 解析标签，获取字段名
func (c *Calculator) parseTag(tag string) string {
	// 如果标签包含逗号，只取第一部分
	if idx := strings.Index(tag, ","); idx != -1 {
		tag = tag[:idx]
	}

	// 去掉 column: 前缀（针对 gorm 标签）
	if strings.HasPrefix(tag, "column:") {
		tag = strings.TrimPrefix(tag, "column:")
	}

	return tag
}

// Diff 计算两个对象之间的差异
func (c *Calculator) Diff(current, old interface{}) map[string]interface{} {
	if old == nil {
		return nil
	}

	// 计算两个对象的哈希值
	currentHash := c.RefreshHash(current)
	oldHash := c.RefreshHash(old)

	diff := make(map[string]interface{})
	t := reflect.TypeOf(current)
	v := reflect.ValueOf(current)

	// 如果是指针，获取指向的元素
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
		v = v.Elem()
	}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)
		value := v.Field(i)

		// 跳过 FieldHash 字段
		if field.Name == "FieldHash" {
			continue
		}

		// 获取指定标签
		tag := field.Tag.Get(c.tagName)
		if tag == "" || tag == "-" {
			continue
		}

		fieldName := c.parseTag(tag)
		if fieldName == "" {
			continue
		}

		// 获取当前字段和旧字段的哈希值
		currentFieldHash := currentHash[fieldName]
		oldFieldHash := oldHash[fieldName]

		if currentFieldHash != oldFieldHash {
			fieldValue := value.Interface()
			diff[fieldName] = fieldValue
		}
	}

	return diff
}

// DiffWithRefresh 计算两个对象之间的差异（如果对象实现了 Differ 接口，会自动刷新哈希）
func (c *Calculator) DiffWithRefresh(current, old interface{}) map[string]interface{} {
	if old == nil {
		return nil
	}

	// 如果对象实现了 Differ 接口，刷新哈希值
	if currentDiffer, ok := current.(Differ); ok {
		currentHash := c.RefreshHash(current)
		currentDiffer.SetFieldHash(currentHash)
	}

	if oldDiffer, ok := old.(Differ); ok {
		oldHash := c.RefreshHash(old)
		oldDiffer.SetFieldHash(oldHash)
	}

	return c.Diff(current, old)
}

// 全局默认计算器实例
var defaultCalculator = NewCalculator()

// RefreshHash 使用默认计算器刷新哈希
func RefreshHash(obj interface{}) map[string]string {
	return defaultCalculator.RefreshHash(obj)
}

// Diff 使用默认计算器计算差异
func Diff(current, old interface{}) map[string]interface{} {
	return defaultCalculator.Diff(current, old)
}

// DiffWithRefresh 使用默认计算器计算差异（自动刷新哈希）
func DiffWithRefresh(current, old interface{}) map[string]interface{} {
	return defaultCalculator.DiffWithRefresh(current, old)
}

// WithGormTag 创建使用 gorm 标签的计算器
func WithGormTag() *Calculator {
	return NewCalculator().WithTagName("gorm")
}

// WithBsonTag 创建使用 bson 标签的计算器
func WithBsonTag() *Calculator {
	return NewCalculator().WithTagName("bson")
}

// WithJsonTag 创建使用 json 标签的计算器
func WithJsonTag() *Calculator {
	return NewCalculator().WithTagName("json")
}
