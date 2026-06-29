#!/bin/bash

echo "========================================="
echo "密码加密问题诊断"
echo "========================================="
echo

# 测试1：注册新用户
echo "1. 注册测试用户..."
echo

NEW_USER="testuser_$(date +%s)"
NEW_PASS="Test1234"
NEW_PASS_HASH=$(echo -n "$NEW_PASS" | openssl dgst -sha256 | awk '{print $2}')

echo "用户名: $NEW_USER"
echo "明文密码: $NEW_PASS"
echo "SHA-256: $NEW_PASS_HASH"
echo

curl -X POST 'http://localhost:3000/api/user/register?turnstile=' \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$NEW_USER\",\"password\":\"$NEW_PASS_HASH\"}" 2>/dev/null | jq

echo
echo "2. 用新账号登录..."
echo

curl -X POST 'http://localhost:3000/api/user/login?turnstile=' \
  -H 'Content-Type: application/json' \
  -d "{\"username\":\"$NEW_USER\",\"password\":\"$NEW_PASS_HASH\"}" 2>/dev/null | jq

echo
echo "========================================="
echo "诊断完成"
echo "========================================="
echo
echo "如果新用户登录成功，说明："
echo "✅ 前端加密工作正常"
echo "✅ 后端验证工作正常"
echo "❌ 旧用户 lexihc@qq.com 需要重置密码"
echo
echo "========================================="
