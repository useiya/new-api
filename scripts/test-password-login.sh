#!/bin/bash

# 密码加密登录调试脚本

echo "=================================="
echo "密码加密登录调试"
echo "=================================="
echo

# 测试密码
TEST_PASSWORD="abcd1234"

# 计算 SHA-256 哈希
HASH=$(echo -n "$TEST_PASSWORD" | openssl dgst -sha256 | awk '{print $2}')

echo "1. 原始密码: $TEST_PASSWORD"
echo "2. SHA-256 哈希: $HASH"
echo

# 测试登录请求
echo "3. 测试登录请求..."
echo

curl -X POST http://localhost:3000/api/user/login?turnstile= \
  -H "Content-Type: application/json" \
  -d "{\"username\":\"lexihc\",\"password\":\"$HASH\"}" \
  -v

echo
echo
echo "=================================="
echo "排查建议："
echo "=================================="
echo
echo "如果返回 '无效的参数'，可能原因："
echo
echo "1. 后端未正确解析 JSON"
echo "   检查: Content-Type 是否为 application/json"
echo
echo "2. 用户名或密码为空"
echo "   检查: 哈希值是否正确生成"
echo
echo "3. 请求体格式错误"
echo "   检查: JSON 格式是否正确"
echo
echo "=================================="
echo "前端浏览器测试："
echo "=================================="
echo
echo "1. 打开浏览器开发者工具 (F12)"
echo "2. 进入 Console 标签"
echo "3. 运行以下代码测试 SHA-256："
echo
cat << 'JS'
async function testHash() {
  const password = 'abcd1234';
  const msgBuffer = new TextEncoder().encode(password);
  const hashBuffer = await crypto.subtle.digest('SHA-256', msgBuffer);
  const hashArray = Array.from(new Uint8Array(hashBuffer));
  const hashHex = hashArray.map(b => b.toString(16).padStart(2, '0')).join('');
  console.log('原始密码:', password);
  console.log('SHA-256:', hashHex);
  return hashHex;
}
testHash();
JS
echo
echo "=================================="
