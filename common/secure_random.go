package common

import (
	crand "crypto/rand"
	"encoding/base64"
	"math/big"
)

// GenerateSecureRandomString 生成密码学安全的随机字符串
func GenerateSecureRandomString(length int) string {
	bytes := make([]byte, length)
	if _, err := crand.Read(bytes); err != nil {
		panic(err)
	}
	return base64.RawURLEncoding.EncodeToString(bytes)[:length]
}

// GenerateSecureRandomBytes 生成密码学安全的随机字节
func GenerateSecureRandomBytes(length int) ([]byte, error) {
	bytes := make([]byte, length)
	if _, err := crand.Read(bytes); err != nil {
		return nil, err
	}
	return bytes, nil
}

// SecureRandomInt 生成 [0, max) 范围内的密码学安全随机数
func SecureRandomInt(max int64) int64 {
	n, err := crand.Int(crand.Reader, big.NewInt(max))
	if err != nil {
		panic(err)
	}
	return n.Int64()
}

// SecureRandomChoice 从切片中安全随机选择一个元素
func SecureRandomChoice[T any](items []T) T {
	if len(items) == 0 {
		var zero T
		return zero
	}
	idx := SecureRandomInt(int64(len(items)))
	return items[idx]
}

// GenerateStrongPassword 生成强密码（包含大小写字母、数字、特殊字符）
func GenerateStrongPassword(length int) string {
	if length < 8 {
		length = 8
	}

	const (
		lowercase = "abcdefghijklmnopqrstuvwxyz"
		uppercase = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"
		digits    = "0123456789"
		special   = "!@#$%^&*()-_=+[]{}|;:,.<>?"
		all       = lowercase + uppercase + digits + special
	)

	password := make([]byte, length)

	// 确保至少包含每种类型的字符
	password[0] = lowercase[SecureRandomInt(int64(len(lowercase)))]
	password[1] = uppercase[SecureRandomInt(int64(len(uppercase)))]
	password[2] = digits[SecureRandomInt(int64(len(digits)))]
	password[3] = special[SecureRandomInt(int64(len(special)))]

	// 填充剩余字符
	for i := 4; i < length; i++ {
		password[i] = all[SecureRandomInt(int64(len(all)))]
	}

	// 随机打乱
	for i := range password {
		j := SecureRandomInt(int64(len(password)))
		password[i], password[j] = password[j], password[i]
	}

	return string(password)
}
