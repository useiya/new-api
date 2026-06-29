# IP 地理位置访问控制 - WEB 页面提示功能

## ✅ 更新完成

现在被禁止的 IP 在访问 WEB 页面时会显示友好的提示页面，而不是 JSON 错误。

---

## 🎨 显示效果

### API 请求（JSON 响应）

```bash
curl -H "X-Real-IP: 1.2.3.4" http://yoursite.com/api/user/self
```

**响应：**
```json
{
  "success": false,
  "message": "Access denied: Your region is not allowed to access this service",
  "error": {
    "code": "GEO_BLOCKED",
    "country": "CN"
  }
}
```

---

### WEB 页面访问（HTML 响应）

```bash
curl -H "X-Real-IP: 1.2.3.4" http://yoursite.com/
```

**响应：** 显示精美的 HTML 提示页面

---

## 📱 HTML 页面预览

```
┌─────────────────────────────────────────┐
│                                         │
│              🚫                         │
│                                         │
│         Access Denied                   │
│                                         │
│  We're sorry, but access to this       │
│  service is not available in your      │
│  region.                                │
│                                         │
│  ┌───────────────────────────────────┐ │
│  │ Your IP Address:    1.2.3.4       │ │
│  │ Country/Region:     CN            │ │
│  │ Error Code:         GEO_BLOCKED   │ │
│  └───────────────────────────────────┘ │
│                                         │
│  If you believe this is a mistake,     │
│  please contact the system             │
│  administrator.                         │
│                                         │
│  support@example.com                   │
│                                         │
└─────────────────────────────────────────┘
```

---

## 🎨 页面特性

### 设计特点

- ✅ **渐变背景**（紫色渐变，现代美观）
- ✅ **动画效果**（滑入动画，提升用户体验）
- ✅ **响应式设计**（手机/平板/电脑自适应）
- ✅ **清晰信息**（显示 IP、国家代码、错误代码）
- ✅ **联系方式**（可配置支持邮箱）
- ✅ **专业外观**（符合现代 Web 设计标准）

### 颜色方案

- 背景渐变：`#667eea` → `#764ba2`
- 卡片背景：白色 + 阴影
- 图标渐变：`#f093fb` → `#f5576c`
- 文字颜色：深灰 `#2d3748`
- 辅助文字：灰色 `#718096`

---

## 🔧 智能判断逻辑

系统会自动判断请求类型：

### API 请求（返回 JSON）

以下情况返回 JSON：
- URL 路径以 `/api/` 开头
- URL 路径以 `/v1/` 开头
- Content-Type 包含 `application/json`
- Accept 包含 `application/json`

### WEB 页面请求（返回 HTML）

不满足上述条件的请求返回 HTML 页面。

---

## 📋 实际使用场景

### 场景 1：用户访问首页

```
用户在浏览器输入: https://yoursite.com
↓
检测到来自被禁止地区的 IP
↓
显示精美的 HTML 提示页面
↓
用户看到清晰的错误说明和联系方式
```

### 场景 2：API 客户端调用

```
客户端调用: POST /api/chat/completions
↓
检测到来自被禁止地区的 IP
↓
返回 JSON 错误响应
↓
客户端正确解析错误码 GEO_BLOCKED
```

### 场景 3：AJAX 请求

```
前端 fetch('/api/user/self')
↓
检测到 Accept: application/json
↓
返回 JSON 错误响应
↓
前端显示友好错误提示
```

---

## 🛠️ 自定义 HTML 页面

如果你想自定义提示页面，编辑 `middleware/geo_filter.go` 中的 `getBlockedHTML` 函数：

```go
func getBlockedHTML(countryCode, ip string) string {
    return `<!DOCTYPE html>
    <html>
    <head>
        <title>访问受限</title>
        <!-- 自定义样式 -->
    </head>
    <body>
        <!-- 自定义内容 -->
    </body>
    </html>`
}
```

### 自定义建议

1. **修改联系邮箱**
   ```html
   <a href="mailto:your-support@example.com">your-support@example.com</a>
   ```

2. **添加公司 Logo**
   ```html
   <img src="/logo.png" alt="Company Logo" style="width: 120px; margin-bottom: 20px;">
   ```

3. **多语言支持**
   ```go
   // 根据 Accept-Language 返回不同语言的页面
   lang := c.GetHeader("Accept-Language")
   if strings.Contains(lang, "zh") {
       return getBlockedHTMLChinese(countryCode, ip)
   }
   return getBlockedHTML(countryCode, ip)
   ```

4. **自定义颜色主题**
   ```css
   /* 修改渐变背景 */
   background: linear-gradient(135deg, #your-color1 0%, #your-color2 100%);
   ```

---

## 🌍 多语言版本示例

### 中文版本

```go
func getBlockedHTMLChinese(countryCode, ip string) string {
    return `<!DOCTYPE html>
    <html lang="zh">
    <head>
        <meta charset="UTF-8">
        <title>访问受限</title>
        <!-- 样式保持相同 -->
    </head>
    <body>
        <div class="container">
            <div class="icon">🚫</div>
            <h1>访问受限</h1>
            <p class="subtitle">
                抱歉，本服务在您所在的地区暂不可用。
            </p>
            <div class="info-box">
                <div class="info-row">
                    <span class="info-label">您的 IP 地址：</span>
                    <span class="info-value">` + ip + `</span>
                </div>
                <div class="info-row">
                    <span class="info-label">国家/地区：</span>
                    <span class="info-value">` + countryCode + `</span>
                </div>
                <div class="info-row">
                    <span class="info-label">错误代码：</span>
                    <span class="info-value">GEO_BLOCKED</span>
                </div>
            </div>
            <p class="footer">
                如果您认为这是一个错误，请联系系统管理员。<br>
                <a href="mailto:support@example.com">support@example.com</a>
            </p>
        </div>
    </body>
    </html>`
}
```

---

## 📊 实际测试

### 测试 WEB 页面

```bash
# 使用浏览器访问
# 或用 curl 查看 HTML
curl -H "X-Real-IP: 1.2.3.4" http://localhost:3000/
```

### 测试 API 请求

```bash
# JSON 响应
curl -H "X-Real-IP: 1.2.3.4" \
     -H "Accept: application/json" \
     http://localhost:3000/api/user/self
```

---

## 🔍 调试技巧

### 查看实际响应类型

```bash
# 查看响应头
curl -I -H "X-Real-IP: 1.2.3.4" http://localhost:3000/

# 输出：
# HTTP/1.1 403 Forbidden
# Content-Type: text/html; charset=utf-8  ← HTML 页面
```

```bash
# API 请求
curl -I -H "X-Real-IP: 1.2.3.4" http://localhost:3000/api/user/self

# 输出：
# HTTP/1.1 403 Forbidden
# Content-Type: application/json  ← JSON 响应
```

---

## ✅ 更新总结

| 功能 | 状态 |
|------|------|
| API 请求返回 JSON | ✅ 已实现 |
| WEB 页面返回 HTML | ✅ 已实现 |
| 智能判断请求类型 | ✅ 已实现 |
| 响应式设计 | ✅ 已实现 |
| 动画效果 | ✅ 已实现 |
| 编译测试 | ✅ 通过 |

---

## 🎯 下一步建议

### 立即可做

1. ✅ 修改联系邮箱（`getBlockedHTML` 函数中）
2. ⚪ 测试浏览器访问效果
3. ⚪ 测试 API 客户端响应

### 可选增强

4. ⚪ 添加多语言支持（中文、英文）
5. ⚪ 添加公司 Logo
6. ⚪ 自定义颜色主题
7. ⚪ 添加统计报告功能

---

## 📝 代码变更

**修改文件：** `middleware/geo_filter.go`

**新增功能：**
- `isAPIPath()` - 判断是否为 API 路径
- `isJSONRequest()` - 判断是否为 JSON 请求
- `getBlockedHTML()` - 返回 HTML 提示页面

**修改逻辑：**
- 被阻止时根据请求类型返回不同格式
- API 请求返回 JSON
- 页面请求返回 HTML

---

## 🎉 完成

现在用户访问 WEB 页面时会看到专业的提示页面，而 API 请求仍然返回 JSON 格式！

**效果预览：** 在浏览器中访问被阻止的地区，将看到紫色渐变背景的精美提示页面。
