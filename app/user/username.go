package user

import (
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/ranxx/go-server-template/internal/constants"
	"github.com/ranxx/go-server-template/pkg/utils"
)

// HashName 生成用户名的哈希值
// 生成的哈希值满足 validator 的所有限制：
// - 以字母开头
// - 长度在 4-32 之间
// - 只包含小写字母和数字
func HashName(str ...string) string {
	if len(str) == 0 {
		return ""
	}

	// 生成 MD5 哈希（十六进制，只包含 0-9a-f）
	hash := utils.Hash(str...)

	// 确保以字母开头（如果第一个字符是数字，添加随机字母前缀）
	if len(hash) > 0 && (hash[0] >= '0' && hash[0] <= '9') {
		// 随机选择一个字母 a-z
		randomLetter := rune('a' + utils.Intn()%26)
		hash = string(randomLetter) + hash
	}

	// 调整长度到 4-32 之间（validator 的限制范围）
	if len(hash) < constants.DefaultNameMinLen {
		// 如果太短（几乎不可能，因为 MD5 是 32 字符），用原始哈希补充
		for len(hash) < constants.DefaultNameMinLen {
			hash += utils.Hash(hash)
		}
	}

	// 在 minLen 和 maxLen 之间随机选择一个长度
	targetLen := constants.DefaultNameMinLen + utils.Intn()%(constants.DefaultNameMaxLen-constants.DefaultNameMinLen+1)
	if len(hash) > targetLen {
		hash = hash[:targetLen]
	}

	return hash
}

// NameUnique 生成唯一用户名
// 类似 Discord: username#1234 或 Telegram: @username_hash
// str[0]: 基础用户名
// str[1]: 可选的额外标识符（如用户ID、邮箱等）
func NameUnique(needSuffixHash bool, str ...string) string {
	if len(str) == 0 {
		return ""
	}

	baseName := str[0]

	// 清理用户名：只保留字母、数字、下划线
	baseName = cleanUsername(baseName)

	if baseName == "" {
		baseName = constants.DefaultNamePrefix
	}

	// 如果不使用哈希后缀，直接返回处理后的用户名
	if !needSuffixHash {
		return adjustLength(baseName, constants.SetNameMinLen, constants.SetNameMaxLen)
	}

	// 生成哈希标识符
	var hashInput []string
	hashInput = append(hashInput, baseName)

	// 添加额外的标识符
	if len(str) > 1 {
		hashInput = append(hashInput, str[1])
	}

	// 添加时间戳确保唯一性
	hashInput = append(hashInput, fmt.Sprintf("%d", time.Now().UnixNano()))

	// 生成哈希
	fullHash := utils.Hash(hashInput...)
	hashSuffix := fullHash[:constants.DefaultNameSuffixHashLen]

	// 组合用户名
	username := fmt.Sprintf("%s%s%s", baseName, constants.DefaultNameJoin, hashSuffix)

	return adjustLength(username, constants.SetNameMinLen, constants.SetNameMaxLen)
}

// cleanUsername 清理用户名，只保留安全字符
func cleanUsername(name string) string {
	// 移除特殊字符，只保留字母、数字、下划线
	reg := regexp.MustCompile(`[^a-zA-Z0-9_]`)
	cleaned := reg.ReplaceAllString(name, "")

	// 转换为小写
	cleaned = strings.ToLower(cleaned)

	// 移除开头和结尾的下划线
	cleaned = strings.Trim(cleaned, "_")

	return cleaned
}

// adjustLength 调整用户名长度
func adjustLength(name string, minLen, maxLen int) string {
	// 如果太短，用随机字符填充
	if len(name) < minLen {
		padding := minLen - len(name)
		randomSuffix := utils.Hash(name, fmt.Sprintf("%d", time.Now().UnixNano()))[:padding]
		name = name + randomSuffix
	}

	// 如果太长，截断
	if len(name) > maxLen {
		name = name[:maxLen]
	}

	// 然后随机长度调整 minLen, maxLen 之间
	// 在 minLen 和 maxLen 之间随机选择一个长度
	targetLen := minLen + utils.Intn()%(maxLen-minLen+1)
	if len(name) > targetLen {
		name = name[:targetLen]
	}

	return name
}
