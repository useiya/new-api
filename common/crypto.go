package common

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"log"
	"strings"

	"golang.org/x/crypto/bcrypt"
)

// BcryptCost 定义 bcrypt 哈希强度
// 12 提供更好的安全性，同时保持可接受的性能
const BcryptCost = 12

func GenerateHMACWithKey(key []byte, data string) string {
	h := hmac.New(sha256.New, key)
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func GenerateHMAC(data string) string {
	h := hmac.New(sha256.New, []byte(CryptoSecret))
	h.Write([]byte(data))
	return hex.EncodeToString(h.Sum(nil))
}

func Password2Hash(password string) (string, error) {
	passwordBytes := []byte(password)
	hashedPassword, err := bcrypt.GenerateFromPassword(passwordBytes, BcryptCost)
	return string(hashedPassword), err
}

func IsClientPasswordHash(password string) bool {
	if len(password) != 64 {
		return false
	}
	_, err := hex.DecodeString(password)
	return err == nil
}

func ClientPasswordHash(password string) string {
	if IsClientPasswordHash(password) {
		return strings.ToLower(password)
	}
	sum := sha256.Sum256([]byte(password))
	return hex.EncodeToString(sum[:])
}

func Password2HashForLogin(password string) (string, error) {
	return Password2Hash(ClientPasswordHash(password))
}

func ValidatePasswordAndHash(password string, hash string) bool {
	err := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return err == nil
}

// GetPasswordHashCost 获取密码哈希的 cost 值
func GetPasswordHashCost(hash string) (int, error) {
	cost, err := bcrypt.Cost([]byte(hash))
	return cost, err
}

// NeedPasswordHashUpgrade 检查密码哈希是否需要升级
func NeedPasswordHashUpgrade(hash string) bool {
	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		return false
	}
	return cost < BcryptCost
}

// ValidateAndUpgradePassword 验证密码并在需要时升级哈希
// 返回: (验证结果, 是否需要升级, 新哈希值, 错误)
func ValidateAndUpgradePassword(password string, hash string) (bool, bool, string, error) {
	normalizedPassword := password
	if IsClientPasswordHash(password) {
		normalizedPassword = strings.ToLower(password)
	}

	passwordForStorage := ""
	shouldUpgradeToClientHash := false

	if ValidatePasswordAndHash(normalizedPassword, hash) {
		if IsClientPasswordHash(normalizedPassword) {
			passwordForStorage = normalizedPassword
		} else {
			passwordForStorage = ClientPasswordHash(normalizedPassword)
			shouldUpgradeToClientHash = true
		}
	} else if !IsClientPasswordHash(normalizedPassword) {
		clientHash := ClientPasswordHash(normalizedPassword)
		if !ValidatePasswordAndHash(clientHash, hash) {
			return false, false, "", nil
		}
		passwordForStorage = clientHash
	} else {
		return false, false, "", nil
	}

	// 检查是否需要升级
	cost, err := bcrypt.Cost([]byte(hash))
	if err != nil {
		return true, false, "", err
	}

	if cost < BcryptCost || shouldUpgradeToClientHash {
		// 需要升级
		newHash, err := Password2Hash(passwordForStorage)
		if err != nil {
			log.Printf("Failed to upgrade password hash: %v", err)
			return true, false, "", err
		}
		log.Printf("Password hash upgraded from cost %d to %d", cost, BcryptCost)
		return true, true, newHash, nil
	}

	return true, false, "", nil
}
