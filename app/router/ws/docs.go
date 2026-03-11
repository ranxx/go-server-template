package ws

//go:generate go run ../../../cmd/gen-ws-docs/main.go

import (
	"go/ast"
	"go/parser"
	"go/token"
	"reflect"
	"strings"
	"sync"

	"github.com/gin-gonic/gin"
	"github.com/ranxx/go-server-template/internal/types"
)

// 字段注释映射表
var fieldComments = map[string]map[string]string{
	// "Room": {
	// 	"transaction_id": "交易ID",
	// 	"owner":          "房主ID",
	// },
	// "GameRoomCreateRequest": {
	// 	"transaction_id": "交易ID 没有就不传",
	// },
	// "GameRoomJoinNotify": {
	// 	"users": "新加入的用户",
	// },
	// "GameTurntableSettleNotify": {
	// 	"loser":  "输的用户ID",
	// 	"winers": "赢的用户ID列表",
	// 	"amount": "结算金额",
	// },
	// "GameTimbermanMatchRequest": {
	// 	"total_amount": "总押注金额",
	// 	"split_amount": "单人押注金额",
	// 	"chain_type":   "链类型 (ethereum, megaeth)",
	// 	"coin_type":    "币种 (USDM)",
	// 	"token":        "支付代币地址",
	// },
}

// 源码注释映射表
var sourceComments = make(map[string]map[string]string)
var StaticSourceComments = make(map[string]map[string]string)
var sourceOnce sync.Once

func initSourceComments() {
	sourceOnce.Do(func() {
		// 先加载静态生成的注释
		for k, v := range StaticSourceComments {
			if _, ok := sourceComments[k]; !ok {
				sourceComments[k] = v
			} else {
				for fk, fv := range v {
					sourceComments[k][fk] = fv
				}
			}
		}
		// 尝试从源码目录解析（本地开发环境）
		parseCommentsInDir("internal/types")
		parseCommentsInDir("internal/models")
	})
}

func parseCommentsInDir(dir string) {
	fset := token.NewFileSet()
	pkgs, err := parser.ParseDir(fset, dir, nil, parser.ParseComments)
	if err != nil {
		return
	}

	for _, pkg := range pkgs {
		for _, file := range pkg.Files {
			for _, decl := range file.Decls {
				genDecl, ok := decl.(*ast.GenDecl)
				if !ok || genDecl.Tok != token.TYPE {
					continue
				}

				for _, spec := range genDecl.Specs {
					typeSpec, ok := spec.(*ast.TypeSpec)
					if !ok {
						continue
					}

					structType, ok := typeSpec.Type.(*ast.StructType)
					if !ok {
						continue
					}

					structName := typeSpec.Name.Name
					if _, ok := sourceComments[structName]; !ok {
						sourceComments[structName] = make(map[string]string)
					}

					for _, field := range structType.Fields.List {
						if len(field.Names) == 0 {
							continue
						}

						fieldName := field.Names[0].Name
						comment := ""

						// 优先使用 Doc (字段上方的注释)
						if field.Doc != nil {
							comment = strings.TrimSpace(field.Doc.Text())
						}

						// 如果没有 Doc，使用 Comment (字段右侧的注释)
						if comment == "" && field.Comment != nil {
							comment = strings.TrimSpace(field.Comment.Text())
						}

						if comment != "" {
							sourceComments[structName][fieldName] = comment
						}
					}
				}
			}
		}
	}
}

var result []map[string]interface{}
var resultOnce sync.Once

// GameMessages 返回游戏消息JSON数据，包含完整的消息结构定义
func (w *Ws) GameMessages(ctx *gin.Context) (any, error) {
	if len(types.GameMsgs) == 0 {
		return map[string]interface{}{
			"error": "GameMsgs is empty",
			"count": 0,
		}, nil
	}

	initSourceComments()

	resultOnce.Do(func() {
		// 先收集所有的消息ID并排序
		var msgIDs []uint16
		for msgID := range types.GameMsgs {
			msgIDs = append(msgIDs, msgID)
		}

		// 按ID排序
		for i := 0; i < len(msgIDs); i++ {
			for j := i + 1; j < len(msgIDs); j++ {
				if msgIDs[i] > msgIDs[j] {
					msgIDs[i], msgIDs[j] = msgIDs[j], msgIDs[i]
				}
			}
		}

		// 按排序后的ID顺序构建结果
		for _, msgID := range msgIDs {
			gameMsg := types.GameMsgs[msgID]
			msgData := map[string]interface{}{
				"id":     msgID,
				"kind":   gameMsg.Kind,
				"desc":   gameMsg.Desc,
				"schema": generateMessageSchema(gameMsg.Data),
				"fields": generateFieldsFromMessage(gameMsg.Data),
			}

			// 添加示例数据
			if example := generateExampleData(gameMsg.Data); example != nil {
				msgData["example"] = example
			}

			result = append(result, msgData)
		}
	})

	return map[string]interface{}{
		"count":    len(result),
		"messages": result,
	}, nil
}

// generateMessageSchema 生成消息结构的 JSON Schema
func generateMessageSchema(msg interface{}) map[string]interface{} {
	if msg == nil {
		return nil
	}

	t := reflect.TypeOf(msg)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	return typeToSchema(t)
}

// typeToSchema 将 Go 类型转换为 JSON Schema
func typeToSchema(t reflect.Type) map[string]interface{} {
	switch t.Kind() {
	case reflect.Struct:
		return structToSchema(t)
	case reflect.Slice:
		return map[string]interface{}{
			"type":  "array",
			"items": typeToSchema(t.Elem()),
		}
	case reflect.Map:
		return map[string]interface{}{
			"type":                 "object",
			"additionalProperties": typeToSchema(t.Elem()),
		}
	case reflect.Ptr:
		return typeToSchema(t.Elem())
	case reflect.String:
		return map[string]interface{}{"type": "string"}
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return map[string]interface{}{"type": "integer"}
	case reflect.Float32, reflect.Float64:
		return map[string]interface{}{"type": "number"}
	case reflect.Bool:
		return map[string]interface{}{"type": "boolean"}
	case reflect.Interface:
		return map[string]interface{}{"type": "object"}
	default:
		return map[string]interface{}{"type": "string"}
	}
}

// structToSchema 将结构体转换为 JSON Schema
func structToSchema(t reflect.Type) map[string]interface{} {
	schema := map[string]interface{}{
		"type":       "object",
		"properties": make(map[string]interface{}),
	}

	properties := schema["properties"].(map[string]interface{})
	var required []string

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// 跳过私有字段和忽略的字段
		if !field.IsExported() || field.Tag.Get("json") == "-" {
			continue
		}

		// 处理嵌入字段
		if field.Anonymous {
			embeddedSchema := typeToSchema(field.Type)
			if embeddedProps, ok := embeddedSchema["properties"].(map[string]interface{}); ok {
				for k, v := range embeddedProps {
					properties[k] = v
				}
			}
			if embeddedRequired, ok := embeddedSchema["required"].([]string); ok {
				required = append(required, embeddedRequired...)
			}
			continue
		}

		// 获取 JSON 标签
		jsonTag := field.Tag.Get("json")
		fieldName := field.Name
		if jsonTag != "" && jsonTag != "-" {
			if idx := indexOf(jsonTag, ","); idx != -1 {
				fieldName = jsonTag[:idx]
			} else {
				fieldName = jsonTag
			}
		}

		// 生成字段 schema
		fieldSchema := typeToSchema(field.Type)

		// 添加描述信息
		if comment := getComment(field, t.Name(), fieldName); comment != "" {
			fieldSchema["description"] = comment
		}

		properties[fieldName] = fieldSchema

		// 检查是否为必填字段（没有 omitempty 标签）
		if jsonTag == "" || indexOf(jsonTag, "omitempty") == -1 {
			required = append(required, fieldName)
		}
	}

	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

// generateExampleData 生成示例数据
func generateExampleData(msg interface{}) interface{} {
	if msg == nil {
		return nil
	}

	// 对于包含 map[any]any 的类型，暂时跳过示例生成
	t := reflect.TypeOf(msg)
	if hasUnsupportedMapType(t) {
		return nil
	}

	// 创建一个新的实例并填充示例值
	if t.Kind() == reflect.Ptr {
		v := reflect.New(t.Elem())
		fillExampleValues(v.Elem())
		return v.Interface()
	}

	v := reflect.New(t)
	fillExampleValues(v.Elem())
	return v.Interface()
}

// hasUnsupportedMapType 检查类型是否包含不支持的 map[any]any
func hasUnsupportedMapType(t reflect.Type) bool {
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	switch t.Kind() {
	case reflect.Map:
		return t.Key().Kind() == reflect.Interface && t.Elem().Kind() == reflect.Interface
	case reflect.Struct:
		for i := 0; i < t.NumField(); i++ {
			if hasUnsupportedMapType(t.Field(i).Type) {
				return true
			}
		}
	case reflect.Slice:
		return hasUnsupportedMapType(t.Elem())
	}
	return false
}

// fillExampleValues 填充示例值
func fillExampleValues(v reflect.Value) {
	if !v.IsValid() || !v.CanSet() {
		return
	}

	t := v.Type()

	switch t.Kind() {
	case reflect.String:
		v.SetString("example_string")
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		v.SetInt(123)
	case reflect.Float32, reflect.Float64:
		v.SetFloat(123.45)
	case reflect.Bool:
		v.SetBool(true)
	case reflect.Struct:
		for i := 0; i < v.NumField(); i++ {
			field := v.Field(i)
			if field.CanSet() {
				fillExampleValues(field)
			}
		}
	case reflect.Slice:
		// 创建一个包含一个元素的示例切片
		slice := reflect.MakeSlice(t, 1, 1)
		elem := slice.Index(0)
		if elem.CanSet() {
			fillExampleValues(elem)
		}
		v.Set(slice)
	case reflect.Map:
		// 创建一个包含示例键值对的映射
		m := reflect.MakeMap(t)
		keyType := t.Key()
		valType := t.Elem()

		// 对于 map[any]any 类型，使用字符串键和字符串值
		if keyType.Kind() == reflect.Interface && valType.Kind() == reflect.Interface {
			key := reflect.ValueOf("example_key")
			val := reflect.ValueOf("example_value")
			m.SetMapIndex(key, val)
			v.Set(m)
		} else if keyType.Kind() == reflect.String {
			key := reflect.ValueOf("example_key")
			val := reflect.New(valType).Elem()
			fillExampleValues(val)
			m.SetMapIndex(key, val)
			v.Set(m)
		}
	case reflect.Ptr:
		// 创建指针指向的值
		elemType := t.Elem()
		elem := reflect.New(elemType)
		fillExampleValues(elem.Elem())
		v.Set(elem)
	}
}

// generateFieldsFromMessage 从消息生成字段信息（适用于HTML页面的格式）
func generateFieldsFromMessage(msg interface{}) []map[string]interface{} {
	if msg == nil {
		return nil
	}

	t := reflect.TypeOf(msg)
	if t.Kind() == reflect.Ptr {
		t = t.Elem()
	}

	return structToFields(t)
}

// structToFields 将结构体转换为字段数组
func structToFields(t reflect.Type) []map[string]interface{} {
	if t.Kind() != reflect.Struct {
		return nil
	}

	var fields []map[string]interface{}

	for i := 0; i < t.NumField(); i++ {
		field := t.Field(i)

		// 跳过私有字段和忽略的字段
		if !field.IsExported() || field.Tag.Get("json") == "-" {
			continue
		}

		// 处理嵌入字段
		if field.Anonymous {
			embeddedFields := structToFields(field.Type)
			fields = append(fields, embeddedFields...)
			continue
		}

		// 获取 JSON 标签
		jsonTag := field.Tag.Get("json")
		fieldName := field.Name
		if jsonTag != "" && jsonTag != "-" {
			if idx := indexOf(jsonTag, ","); idx != -1 {
				fieldName = jsonTag[:idx]
			} else {
				fieldName = jsonTag
			}
		}

		// 生成字段信息
		fieldInfo := map[string]interface{}{
			"json_name": fieldName,
			"type":      getFieldTypeString(field.Type),
			"example":   getExampleValue(field.Type),
		}

		// 添加字段注释
		if comment := getComment(field, t.Name(), fieldName); comment != "" {
			fieldInfo["comment"] = comment
		}

		// 添加嵌套字段（如果是结构体或包含结构体的切片）
		if nestedFields := getNestedFields(field.Type); len(nestedFields) > 0 {
			fieldInfo["nested_fields"] = nestedFields
		}

		fields = append(fields, fieldInfo)
	}

	return fields
}

// getFieldTypeString 获取字段类型的字符串表示
func getFieldTypeString(t reflect.Type) string {
	switch t.Kind() {
	case reflect.String:
		return "string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return "integer"
	case reflect.Float32, reflect.Float64:
		return "number"
	case reflect.Bool:
		return "boolean"
	case reflect.Slice:
		return "array<" + getFieldTypeString(t.Elem()) + ">"
	case reflect.Map:
		return "object"
	case reflect.Ptr:
		return getFieldTypeString(t.Elem())
	case reflect.Struct:
		return t.Name()
	case reflect.Interface:
		return "any"
	default:
		return "unknown"
	}
}

// getExampleValue 获取字段的示例值
func getExampleValue(t reflect.Type) interface{} {
	switch t.Kind() {
	case reflect.String:
		return "example_string"
	case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
		return 123
	case reflect.Float32, reflect.Float64:
		return 123.45
	case reflect.Bool:
		return true
	case reflect.Slice:
		// 返回包含一个示例元素的数组
		elem := getExampleValue(t.Elem())
		return []interface{}{elem}
	case reflect.Map:
		// 返回一个示例映射
		return map[string]interface{}{"example_key": "example_value"}
	case reflect.Ptr:
		return getExampleValue(t.Elem())
	case reflect.Struct:
		// 对于结构体，创建一个示例对象
		v := reflect.New(t)
		fillExampleValues(v.Elem())
		return v.Interface()
	case reflect.Interface:
		return "example_value"
	default:
		return nil
	}
}

// getNestedFields 获取嵌套字段（用于结构体或包含结构体的切片）
func getNestedFields(t reflect.Type) []map[string]interface{} {
	switch t.Kind() {
	case reflect.Struct:
		return structToFields(t)
	case reflect.Slice:
		if t.Elem().Kind() == reflect.Struct {
			return structToFields(t.Elem())
		}
		// 对于指针类型的切片
		if t.Elem().Kind() == reflect.Ptr && t.Elem().Elem().Kind() == reflect.Struct {
			return structToFields(t.Elem().Elem())
		}
	case reflect.Ptr:
		return getNestedFields(t.Elem())
	}
	return nil
}

// 辅助函数
func indexOf(s, substr string) int {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return i
		}
	}
	return -1
}

func extractComment(gormTag string) string {
	// 从 gorm 标签中提取注释
	// 格式如: "column:name;type:varchar(64);comment:用户名"
	parts := splitByChar(gormTag, ';')
	for _, part := range parts {
		if len(part) > 8 && part[:8] == "comment:" {
			return part[8:]
		}
	}
	return ""
}

func splitByChar(s string, sep rune) []string {
	var result []string
	var current string

	for _, r := range s {
		if r == sep {
			if current != "" {
				result = append(result, current)
				current = ""
			}
		} else {
			current += string(r)
		}
	}

	if current != "" {
		result = append(result, current)
	}

	return result
}

// getComment 获取字段注释，优先级：fieldComments > 源码注释 > comment标签 > gorm标签comment
func getComment(field reflect.StructField, structName, fieldName string) string {
	// 1. 检查手动映射表 (按 JSON 名称)
	if structComments, ok := fieldComments[structName]; ok {
		if comment, ok := structComments[fieldName]; ok {
			return comment
		}
	}

	// 2. 检查源码注释 (按 Go 字段名)
	if structComments, ok := sourceComments[structName]; ok {
		if comment, ok := structComments[field.Name]; ok {
			return comment
		}
	}

	// 3. 检查 comment 标签
	if comment := field.Tag.Get("comment"); comment != "" {
		return comment
	}

	// 4. 检查 gorm 标签中的 comment
	if gormTag := field.Tag.Get("gorm"); gormTag != "" {
		if comment := extractComment(gormTag); comment != "" {
			return comment
		}
	}

	return ""
}
