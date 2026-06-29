/*
Copyright (C) 2023-2026 QuantumNous

This program is free software: you can redistribute it and/or modify
it under the terms of the GNU Affero General Public License as
published by the Free Software Foundation, either version 3 of the
License, or (at your option) any later version.

This program is distributed in the hope that it will be useful,
but WITHOUT ANY WARRANTY; without even the implied warranty of
MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE. See the
GNU Affero General Public License for more details.

You should have received a copy of the GNU Affero General Public License
along with this program. If not, see <https://www.gnu.org/licenses/>.

For commercial licensing, please contact support@quantumnous.com
*/

/**
 * 密码加密工具
 * 使用 SHA-256 对密码进行单向哈希加密
 */

/**
 * SHA-256 哈希函数
 * @param message 要哈希的字符串
 * @returns 十六进制哈希字符串
 */
export async function sha256(message: string): Promise<string> {
  // 将字符串转换为 Uint8Array
  const msgBuffer = new TextEncoder().encode(message)

  // 使用 Web Crypto API 进行哈希
  const hashBuffer = await crypto.subtle.digest('SHA-256', msgBuffer)

  // 将 ArrayBuffer 转换为十六进制字符串
  const hashArray = Array.from(new Uint8Array(hashBuffer))
  const hashHex = hashArray.map((b) => b.toString(16).padStart(2, '0')).join('')

  return hashHex
}

/**
 * 加密密码（用于登录/注册）
 * @param password 明文密码
 * @returns 加密后的密码
 */
export async function encryptPassword(password: string): Promise<string> {
  // 使用 SHA-256 哈希
  return sha256(password)
}

/**
 * 验证密码强度
 * @param password 密码
 * @returns 是否符合强度要求
 */
export function isPasswordStrong(password: string): boolean {
  // 至少 8 位
  if (password.length < 8) return false

  // 包含大小写字母、数字
  const hasUpperCase = /[A-Z]/.test(password)
  const hasLowerCase = /[a-z]/.test(password)
  const hasNumber = /[0-9]/.test(password)

  return hasUpperCase && hasLowerCase && hasNumber
}

/**
 * 获取密码强度描述
 * @param password 密码
 * @returns 强度描述
 */
export function getPasswordStrength(password: string): {
  strength: 'weak' | 'medium' | 'strong'
  message: string
} {
  if (password.length < 6) {
    return { strength: 'weak', message: 'Too short (minimum 8 characters)' }
  }

  if (password.length < 8) {
    return { strength: 'weak', message: 'Weak (at least 8 characters)' }
  }

  const hasUpperCase = /[A-Z]/.test(password)
  const hasLowerCase = /[a-z]/.test(password)
  const hasNumber = /[0-9]/.test(password)
  const hasSpecial = /[!@#$%^&*(),.?":{}|<>]/.test(password)

  const criteriaCount = [
    hasUpperCase,
    hasLowerCase,
    hasNumber,
    hasSpecial,
  ].filter(Boolean).length

  if (criteriaCount >= 4) {
    return { strength: 'strong', message: 'Strong password' }
  }

  if (criteriaCount >= 3) {
    return { strength: 'medium', message: 'Medium strength' }
  }

  return {
    strength: 'weak',
    message: 'Weak (add uppercase, lowercase, and numbers)',
  }
}
