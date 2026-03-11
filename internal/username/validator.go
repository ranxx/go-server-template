package username

import (
	"fmt"
	"regexp"
	"strings"
	"unicode"
)

var (
	_validator *UsernameValidator
)

// UsernameValidator 用户名验证器
type UsernameValidator struct {
	exactBlacklist map[string]bool // 精确匹配的黑名单
	fuzzyBlacklist map[string]bool // 模糊匹配的黑名单
	usernameRegex  *regexp.Regexp  // 正则表达式
}

// Init 创建用户名验证器
func Init() *UsernameValidator {
	exactBlacklist := map[string]bool{
		"admin":     true,
		"support":   true,
		"official":  true,
		"telegram":  true,
		"twitter":   true,
		"system":    true,
		"root":      true,
		"staff":     true,
		"moderator": true,
		"mod":       true,
	}

	fuzzyBlacklist := map[string]bool{
		"admin":    true,
		"official": true,
		"staff":    true,
		"mod":      true,
		"support":  true,
	}

	// 正则：^[a-z][a-z0-9_]{2,30}[a-z0-9]$
	// 说明：以字母开头，中间2-30个字符（字母/数字/下划线），以字母或数字结尾（总长度4-32）
	// 注意：不能全是数字或下划线的检查在代码逻辑中实现
	regex := regexp.MustCompile(`^[a-z][a-z0-9_]{2,30}[a-z0-9]$`)

	_validator = &UsernameValidator{
		exactBlacklist: exactBlacklist,
		fuzzyBlacklist: fuzzyBlacklist,
		usernameRegex:  regex,
	}
	return _validator
}

func Get() *UsernameValidator {
	if _validator != nil {
		return _validator
	}
	_init := Init()
	return _init
}

// Validate 验证用户名
func (v *UsernameValidator) Validate(username string) (string, []string) {
	// 1. 去除空格并转为小写
	username = strings.ToLower(username)

	var errors []string

	// 2. 检查长度
	if len(username) < 4 {
		errors = append(errors, "用户名太短（最少4个字符）")
	}
	if len(username) > 32 {
		errors = append(errors, "用户名太长（最多32个字符）")
	}

	// 3. 检查是否以字母开头
	if len(username) > 0 {
		firstChar := rune(username[0])
		if !(firstChar >= 'a' && firstChar <= 'z') {
			errors = append(errors, "必须以字母开头")
		}

		// 4. 检查是否以下划线结尾
		if username[len(username)-1] == '_' {
			errors = append(errors, "不能以下划线结尾")
		}

		// 5. 检查是否包含非法字符（只允许字母、数字、下划线）
		for _, ch := range username {
			if !((ch >= 'a' && ch <= 'z') || (ch >= '0' && ch <= '9') || ch == '_') {
				errors = append(errors, "只能包含字母、数字和下划线")
				break
			}
		}

		// 6. 检查是否纯数字（至少要有一个字母或下划线）
		hasLetterOrUnderscore := false
		for _, ch := range username {
			if (ch >= 'a' && ch <= 'z') || ch == '_' {
				hasLetterOrUnderscore = true
				break
			}
		}
		if !hasLetterOrUnderscore {
			errors = append(errors, "不能是纯数字")
		}

		// 7. 检查连续下划线
		if strings.Contains(username, "__") {
			errors = append(errors, "不能使用连续下划线")
		}
	}

	// 8. 使用正则表达式验证格式
	if !v.usernameRegex.MatchString(username) {
		errors = append(errors, "用户名格式无效")
	}

	// 9. 精确黑名单检查
	if v.exactBlacklist[username] {
		errors = append(errors, "该用户名不可用")
	}

	// 10. 模糊黑名单检查（防冒充）
	for blackWord := range v.fuzzyBlacklist {
		if strings.Contains(username, blackWord) {
			// 检查是否作为独立部分（被下划线包围或边界）
			if v.isIndependentWord(username, blackWord) {
				errors = append(errors, "用户名可能涉及冒充")
				break
			}
		}
	}

	if len(errors) > 0 {
		return "", errors
	}

	return username, nil
}

// isIndependentWord 检查词是否作为独立部分出现
func (v *UsernameValidator) isIndependentWord(username, word string) bool {
	// 情况1：完全匹配（已经在上面的exactBlacklist检查过了）
	if username == word {
		return true
	}

	// 情况2：以下划线加词开头（如 "admin_xxx"）
	if strings.HasPrefix(username, word+"_") {
		return true
	}

	// 情况3：以下划线加词结尾（如 "xxx_admin"）
	if strings.HasSuffix(username, "_"+word) {
		return true
	}

	// 情况4：词被下划线包围（如 "xxx_admin_xxx"）
	if strings.Contains(username, "_"+word+"_") {
		return true
	}

	return false
}

// FormatForDisplay 格式化用户名用于展示
func (v *UsernameValidator) FormatForDisplay(username string) string {
	return strings.ToLower(username)
}

// 辅助函数：检查是否是有效的用户名字符
func isValidUsernameChar(ch rune) bool {
	return unicode.IsLetter(ch) || unicode.IsDigit(ch) || ch == '_'
}

// 可选：更严格的防冒充检查
func (v *UsernameValidator) checkImpersonation(username string) []string {
	var warnings []string

	// 检查常见的冒充模式
	impersonationPatterns := []string{
		"admin", "staff", "support", "official", "moderator", "mod",
	}

	for _, pattern := range impersonationPatterns {
		if strings.Contains(username, pattern) {
			// 检查是否可能是在模仿官方账号
			// 例如：admin123, support_team, official_account 等
			// 这里可以根据业务需求添加更复杂的检查逻辑
			warnings = append(warnings,
				fmt.Sprintf("用户名包含 '%s'，请确保您不是冒充官方账号", pattern))
		}
	}

	return warnings
}
