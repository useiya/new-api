package main

import (
	"fmt"
	"os"

	"golang.org/x/crypto/bcrypt"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Usage: go run update_admin_password.go <sha256_hash>")
		fmt.Println("Example: go run update_admin_password.go e9cee71ab932fde863338d08be4de9dfe39ea049bdafb342ce659ec5450b69ae")
		return
	}

	sha256Hash := os.Args[1]

	// 用 bcrypt 加密 SHA-256 哈希
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(sha256Hash), 10)
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		return
	}

	fmt.Println("========================================")
	fmt.Println("生成的 bcrypt 哈希:")
	fmt.Println(string(hashedPassword))
	fmt.Println("========================================")
	fmt.Println()
	fmt.Println("SQL 更新语句:")
	fmt.Printf("UPDATE users SET password = '%s' WHERE email = 'lexihc@qq.com';\n", string(hashedPassword))
	fmt.Println()
	fmt.Println("或者用 username:")
	fmt.Printf("UPDATE users SET password = '%s' WHERE username = 'lexihc';\n", string(hashedPassword))
	fmt.Println("========================================")
}
