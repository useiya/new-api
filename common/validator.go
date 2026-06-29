package common

import (
	"errors"
	"mime/multipart"
	"net/url"
	"path/filepath"
	"regexp"
	"strings"
)

var (
	// Email 正则表达式
	emailRegex = regexp.MustCompile(`^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\.[a-zA-Z]{2,}$`)

	// Username 正则表达式（3-32 个字符，字母数字下划线短横线）
	usernameRegex = regexp.MustCompile(`^[a-zA-Z0-9_-]{3,32}$`)

	// URL 正则表达式（简化版本）
	urlRegex = regexp.MustCompile(`^https?://[a-zA-Z0-9][-a-zA-Z0-9.]*\.[a-zA-Z]{2,}(/.*)?$`)

	// 允许的图片文件扩展名
	allowedImageExtensions = map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
		".svg":  true,
	}

	// 允许的文档文件扩展名
	allowedDocExtensions = map[string]bool{
		".pdf":  true,
		".doc":  true,
		".docx": true,
		".txt":  true,
		".md":   true,
	}

	// 允许的视频文件扩展名
	allowedVideoExtensions = map[string]bool{
		".mp4":  true,
		".avi":  true,
		".mov":  true,
		".wmv":  true,
		".flv":  true,
		".webm": true,
	}
)

// 错误定义
var (
	ErrInvalidEmail    = errors.New("invalid email format")
	ErrInvalidUsername = errors.New("invalid username format")
	ErrInvalidURL      = errors.New("invalid URL format")
	ErrInvalidFileType = errors.New("invalid file type")
	ErrFileTooLarge    = errors.New("file size exceeds limit")
	ErrEmptyInput      = errors.New("input cannot be empty")
)

// ValidateEmail 验证 Email 格式
func ValidateEmail(email string) error {
	if email == "" {
		return ErrEmptyInput
	}

	if len(email) > 254 {
		return ErrInvalidEmail
	}

	if !emailRegex.MatchString(email) {
		return ErrInvalidEmail
	}

	return nil
}

// ValidateUsername 验证用户名格式
// 规则：3-32 个字符，只允许字母、数字、下划线、短横线
func ValidateUsername(username string) error {
	if username == "" {
		return ErrEmptyInput
	}

	if !usernameRegex.MatchString(username) {
		return errors.New("username must be 3-32 characters and contain only letters, numbers, underscores, and hyphens")
	}

	return nil
}

// ValidatePassword 验证密码强度
// 规则：至少 8 个字符
func ValidatePassword(password string) error {
	if password == "" {
		return ErrEmptyInput
	}

	if len(password) < 8 {
		return errors.New("password must be at least 8 characters")
	}

	if len(password) > 128 {
		return errors.New("password must be less than 128 characters")
	}

	return nil
}

// ValidateURL 验证 URL 格式
func ValidateURL(urlStr string) error {
	if urlStr == "" {
		return ErrEmptyInput
	}

	// 先尝试解析
	parsedURL, err := url.Parse(urlStr)
	if err != nil {
		return ErrInvalidURL
	}

	// 必须有 scheme
	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return errors.New("URL must use http or https scheme")
	}

	// 必须有 host
	if parsedURL.Host == "" {
		return ErrInvalidURL
	}

	// 使用正则进一步验证
	if !urlRegex.MatchString(urlStr) {
		return ErrInvalidURL
	}

	return nil
}

// ValidateFileType 验证文件类型
func ValidateFileType(filename string, allowedTypes []string) error {
	if filename == "" {
		return ErrEmptyInput
	}

	ext := strings.ToLower(filepath.Ext(filename))
	if ext == "" {
		return ErrInvalidFileType
	}

	// 检查是否在允许列表中
	for _, allowed := range allowedTypes {
		if ext == strings.ToLower(allowed) {
			return nil
		}
	}

	return ErrInvalidFileType
}

// ValidateImageFile 验证图片文件
func ValidateImageFile(filename string) error {
	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedImageExtensions[ext] {
		return errors.New("file must be an image (jpg, png, gif, webp, svg)")
	}
	return nil
}

// ValidateDocumentFile 验证文档文件
func ValidateDocumentFile(filename string) error {
	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedDocExtensions[ext] {
		return errors.New("file must be a document (pdf, doc, docx, txt, md)")
	}
	return nil
}

// ValidateVideoFile 验证视频文件
func ValidateVideoFile(filename string) error {
	ext := strings.ToLower(filepath.Ext(filename))
	if !allowedVideoExtensions[ext] {
		return errors.New("file must be a video (mp4, avi, mov, wmv, flv, webm)")
	}
	return nil
}

// ValidateFileSize 验证文件大小
func ValidateFileSize(file *multipart.FileHeader, maxSizeMB int64) error {
	if file == nil {
		return ErrEmptyInput
	}

	maxSizeBytes := maxSizeMB * 1024 * 1024
	if file.Size > maxSizeBytes {
		return ErrFileTooLarge
	}

	return nil
}

// SanitizeInput 清理用户输入（移除前后空格）
func SanitizeInput(input string) string {
	return strings.TrimSpace(input)
}

// ValidateStringLength 验证字符串长度
func ValidateStringLength(input string, minLen, maxLen int) error {
	length := len(input)

	if length < minLen {
		return errors.New("input is too short")
	}

	if length > maxLen {
		return errors.New("input is too long")
	}

	return nil
}

// ValidateAlphanumeric 验证是否只包含字母和数字
func ValidateAlphanumeric(input string) error {
	if input == "" {
		return ErrEmptyInput
	}

	alphanumericRegex := regexp.MustCompile(`^[a-zA-Z0-9]+$`)
	if !alphanumericRegex.MatchString(input) {
		return errors.New("input must contain only letters and numbers")
	}

	return nil
}

// ValidateNoSpecialChars 验证不包含特殊字符（防止注入）
func ValidateNoSpecialChars(input string) error {
	if input == "" {
		return ErrEmptyInput
	}

	// 检查常见的注入字符
	dangerousChars := []string{"<", ">", "&", "\"", "'", ";", "(", ")", "{", "}", "[", "]"}
	for _, char := range dangerousChars {
		if strings.Contains(input, char) {
			return errors.New("input contains forbidden characters")
		}
	}

	return nil
}
