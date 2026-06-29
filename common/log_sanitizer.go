package common

import "regexp"

// 敏感信息脱敏正则表达式
var sensitivePatterns = []*regexp.Regexp{
	// API Keys (sk-xxx, pk-xxx, etc.)
	regexp.MustCompile(`\b(sk|pk|sess|key|apikey)[-_]?[a-zA-Z0-9]{20,}\b`),

	// Bearer tokens
	regexp.MustCompile(`\bBearer\s+[a-zA-Z0-9._-]{20,}`),

	// Authorization headers
	regexp.MustCompile(`(?i)authorization["\s:=]+[a-zA-Z0-9._-]{20,}`),

	// JSON 格式的密码字段
	regexp.MustCompile(`(?i)"(password|passwd|pwd|secret|token|api[_-]?key|access[_-]?token)"\s*:\s*"[^"]+"`),

	// 表单格式的密码字段
	regexp.MustCompile(`(?i)(password|passwd|pwd|secret|token|api[_-]?key|access[_-]?token)[:=][^\s&]+`),

	// 信用卡号 (简单匹配 13-19 位数字)
	regexp.MustCompile(`\b\d{13,19}\b`),

	// Email 地址 (部分脱敏)
	regexp.MustCompile(`\b([a-zA-Z0-9._%+-]+)@([a-zA-Z0-9.-]+\.[a-zA-Z]{2,})\b`),

	// IP 地址 (保留前两段)
	regexp.MustCompile(`\b(\d{1,3}\.\d{1,3})\.\d{1,3}\.\d{1,3}\b`),
}

// SanitizeForLog 脱敏日志中的敏感信息
func SanitizeForLog(s string) string {
	if s == "" {
		return s
	}

	// 处理 API Keys 和 Bearer tokens
	s = sensitivePatterns[0].ReplaceAllStringFunc(s, func(match string) string {
		if len(match) > 10 {
			return match[:6] + "***"
		}
		return "***"
	})

	s = sensitivePatterns[1].ReplaceAllString(s, "Bearer ***")
	s = sensitivePatterns[2].ReplaceAllString(s, "authorization: ***")

	// 处理 JSON 格式的敏感字段
	s = sensitivePatterns[3].ReplaceAllStringFunc(s, func(match string) string {
		// 提取字段名
		re := regexp.MustCompile(`"([^"]+)"`)
		fieldName := re.FindStringSubmatch(match)
		if len(fieldName) > 1 {
			return `"` + fieldName[1] + `":"***"`
		}
		return `"password":"***"`
	})

	// 处理表单格式的敏感字段
	s = sensitivePatterns[4].ReplaceAllStringFunc(s, func(match string) string {
		re := regexp.MustCompile(`^([^:=]+)[:=]`)
		fieldName := re.FindStringSubmatch(match)
		if len(fieldName) > 1 {
			return fieldName[1] + "=***"
		}
		return "password=***"
	})

	// 信用卡号脱敏 (保留前 4 位和后 4 位)
	s = sensitivePatterns[5].ReplaceAllStringFunc(s, func(match string) string {
		if len(match) >= 13 && len(match) <= 19 {
			// 可能是信用卡号
			if len(match) > 8 {
				return match[:4] + "****" + match[len(match)-4:]
			}
		}
		return match
	})

	// Email 脱敏 (保留首字母和域名)
	s = sensitivePatterns[6].ReplaceAllStringFunc(s, func(match string) string {
		parts := regexp.MustCompile(`([^@]+)@`).FindStringSubmatch(match)
		if len(parts) > 1 && len(parts[1]) > 2 {
			return parts[1][:1] + "***@" + regexp.MustCompile(`@(.+)$`).FindStringSubmatch(match)[1]
		}
		return match
	})

	// IP 地址脱敏 (保留前两段)
	s = sensitivePatterns[7].ReplaceAllString(s, "$1.*.*")

	return s
}

// SanitizeJSON 脱敏 JSON 字符串中的敏感字段
func SanitizeJSON(jsonStr string) string {
	return SanitizeForLog(jsonStr)
}

// SanitizeURL 脱敏 URL 中的查询参数
func SanitizeURL(url string) string {
	// 脱敏常见的敏感查询参数
	sensitiveParams := []string{"token", "key", "apikey", "api_key", "password", "secret", "access_token"}

	for _, param := range sensitiveParams {
		re := regexp.MustCompile(`(?i)([\?&])` + param + `=[^&]*`)
		url = re.ReplaceAllString(url, "$1"+param+"=***")
	}

	return url
}
