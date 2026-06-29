package common

import (
	"log"
	"math"
	"strings"
)

// 弱密钥黑名单
var weakSecrets = map[string]bool{
	"random_string": true,
	"secret":        true,
	"changeme":      true,
	"password":      true,
	"123456":        true,
	"admin":         true,
	"test":          true,
	"example":       true,
	"default":       true,
}

// ValidateSecret 验证密钥强度
func ValidateSecret(name string, value string) {
	// 检查长度
	if len(value) < 32 {
		log.Fatalf("%s must be at least 32 characters, got %d", name, len(value))
	}

	// 检查是否为弱密钥
	lowerValue := strings.ToLower(value)
	if weakSecrets[lowerValue] {
		log.Fatalf("%s is using weak default value: %s", name, value)
	}

	// 检查熵（可选，警告级别）
	entropy := calculateEntropy(value)
	if entropy < 3.5 {
		log.Printf("WARNING: %s has low entropy (%.2f), consider using a stronger secret", name, entropy)
	}
}

// calculateEntropy 计算字符串的熵
func calculateEntropy(s string) float64 {
	if len(s) == 0 {
		return 0
	}

	freq := make(map[rune]int)
	for _, c := range s {
		freq[c]++
	}

	var entropy float64
	length := float64(len(s))
	for _, count := range freq {
		p := float64(count) / length
		if p > 0 {
			entropy -= p * math.Log2(p)
		}
	}
	return entropy
}
