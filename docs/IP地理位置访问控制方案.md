# IP地理位置访问控制实现方案

## 📋 需求分析

**核心需求：** 禁止特定国家/地区的IP访问系统（例如：禁止中国大陆IP访问）

---

## 🎯 技术方案

### 方案1：使用 GeoIP2 数据库（推荐）⭐⭐⭐⭐⭐

**优点：**
- ✅ 免费版本可用（MaxMind GeoLite2）
- ✅ 精确度高（国家级95%+准确率）
- ✅ 离线查询，性能高
- ✅ Go官方库支持好 (`oschwald/geoip2-golang`)

**缺点：**
- ❌ 需要定期更新数据库（每月更新）
- ❌ 数据库文件较大（~50MB）

**实现复杂度：** ⭐⭐⭐ (中等)

---

### 方案2：使用在线IP查询API

**优点：**
- ✅ 无需维护数据库
- ✅ 实时更新

**缺点：**
- ❌ 依赖外部服务
- ❌ 有速率限制
- ❌ 影响响应速度
- ❌ 可能产生费用

**实现复杂度：** ⭐⭐ (简单)

**不推荐原因：** 性能差，不适合生产环境

---

### 方案3：使用纯Go实现的IP数据库（IP2Location）

**优点：**
- ✅ 纯Go实现
- ✅ 性能好

**缺点：**
- ❌ 免费版功能有限
- ❌ 商业许可费用较高

---

## 🏆 推荐方案：GeoIP2 + 中间件

### 架构设计

```
用户请求
   ↓
获取真实IP（考虑代理/CDN）
   ↓
GeoIP2查询国家代码
   ↓
检查黑名单/白名单
   ↓
允许/拒绝访问
```

---

## 📦 实现计划

### 第一步：安装GeoIP2库

```bash
go get github.com/oschwald/geoip2-golang
```

### 第二步：下载GeoLite2数据库

**免费版下载：**
1. 注册 MaxMind 账号：https://www.maxmind.com/en/geolite2/signup
2. 下载 GeoLite2-Country.mmdb
3. 放置到 `data/` 目录

**自动更新脚本：**
```bash
#!/bin/bash
# scripts/update-geoip.sh
curl -o data/GeoLite2-Country.mmdb \
  "https://download.maxmind.com/app/geoip_download?edition_id=GeoLite2-Country&license_key=YOUR_KEY&suffix=tar.gz"
```

### 第三步：实现中间件

**文件：** `middleware/geo_filter.go`

```go
package middleware

import (
    "net"
    "net/http"
    "strings"
    
    "github.com/gin-gonic/gin"
    "github.com/oschwald/geoip2-golang"
    "github.com/QuantumNous/new-api/common"
    "github.com/QuantumNous/new-api/logger"
)

var geoipDB *geoip2.Reader

// InitGeoIP 初始化GeoIP数据库
func InitGeoIP(dbPath string) error {
    var err error
    geoipDB, err = geoip2.Open(dbPath)
    if err != nil {
        return fmt.Errorf("failed to open GeoIP database: %w", err)
    }
    logger.SysLog("GeoIP database loaded successfully")
    return nil
}

// CloseGeoIP 关闭GeoIP数据库
func CloseGeoIP() {
    if geoipDB != nil {
        geoipDB.Close()
    }
}

// GeoFilter IP地理位置过滤中间件
func GeoFilter() gin.HandlerFunc {
    return func(c *gin.Context) {
        // 检查功能是否启用
        if !common.GeoFilterEnabled {
            c.Next()
            return
        }
        
        // 获取真实IP
        ip := GetRealIP(c)
        if ip == "" {
            c.Next()
            return
        }
        
        // 解析IP
        parsedIP := net.ParseIP(ip)
        if parsedIP == nil {
            c.Next()
            return
        }
        
        // 查询国家代码
        countryCode, err := GetCountryCode(parsedIP)
        if err != nil {
            logger.LogError(c.Request.Context(), "GeoIP lookup failed: "+err.Error())
            c.Next()
            return
        }
        
        // 检查是否被封禁
        if IsBlocked(countryCode) {
            logger.LogWarn(c.Request.Context(), 
                fmt.Sprintf("Access blocked: IP=%s, Country=%s", ip, countryCode))
            
            c.JSON(http.StatusForbidden, gin.H{
                "success": false,
                "message": "Access denied: Your region is not allowed",
                "error": gin.H{
                    "code": "GEO_BLOCKED",
                    "country": countryCode,
                },
            })
            c.Abort()
            return
        }
        
        // 添加国家信息到上下文（可选）
        c.Set("country_code", countryCode)
        c.Next()
    }
}

// GetRealIP 获取用户真实IP（考虑代理和CDN）
func GetRealIP(c *gin.Context) string {
    // 优先级：X-Real-IP > X-Forwarded-For > RemoteAddr
    
    // Cloudflare / Nginx
    if ip := c.GetHeader("CF-Connecting-IP"); ip != "" {
        return ip
    }
    
    // 标准反向代理
    if ip := c.GetHeader("X-Real-IP"); ip != "" {
        return ip
    }
    
    // 代理链（取第一个）
    if xff := c.GetHeader("X-Forwarded-For"); xff != "" {
        ips := strings.Split(xff, ",")
        if len(ips) > 0 {
            return strings.TrimSpace(ips[0])
        }
    }
    
    // 直接连接
    ip, _, _ := net.SplitHostPort(c.Request.RemoteAddr)
    return ip
}

// GetCountryCode 查询IP对应的国家代码
func GetCountryCode(ip net.IP) (string, error) {
    if geoipDB == nil {
        return "", fmt.Errorf("GeoIP database not initialized")
    }
    
    record, err := geoipDB.Country(ip)
    if err != nil {
        return "", err
    }
    
    return record.Country.IsoCode, nil
}

// IsBlocked 检查国家是否被封禁
func IsBlocked(countryCode string) bool {
    // 白名单模式
    if common.GeoFilterMode == "whitelist" {
        for _, allowed := range common.GeoAllowedCountries {
            if strings.EqualFold(allowed, countryCode) {
                return false
            }
        }
        return true
    }
    
    // 黑名单模式（默认）
    for _, blocked := range common.GeoBlockedCountries {
        if strings.EqualFold(blocked, countryCode) {
            return true
        }
    }
    return false
}
```

### 第四步：配置变量

**文件：** `constant/env.go`

```go
var GeoFilterEnabled bool
var GeoFilterMode string         // "blacklist" 或 "whitelist"
var GeoBlockedCountries []string // 黑名单国家代码
var GeoAllowedCountries []string // 白名单国家代码
var GeoIPDatabasePath string
```

**文件：** `common/init.go`

```go
func initConstantEnv() {
    // ... 现有代码
    
    // IP地理位置过滤配置
    constant.GeoFilterEnabled = GetEnvOrDefaultBool("GEO_FILTER_ENABLED", false)
    constant.GeoFilterMode = GetEnvOrDefaultString("GEO_FILTER_MODE", "blacklist")
    constant.GeoIPDatabasePath = GetEnvOrDefaultString("GEOIP_DATABASE_PATH", "data/GeoLite2-Country.mmdb")
    
    // 解析黑名单
    blockedStr := GetEnvOrDefaultString("GEO_BLOCKED_COUNTRIES", "")
    if blockedStr != "" {
        constant.GeoBlockedCountries = strings.Split(blockedStr, ",")
    }
    
    // 解析白名单
    allowedStr := GetEnvOrDefaultString("GEO_ALLOWED_COUNTRIES", "")
    if allowedStr != "" {
        constant.GeoAllowedCountries = strings.Split(allowedStr, ",")
    }
}
```

### 第五步：注册中间件

**文件：** `main.go`

```go
func main() {
    // ... 现有代码
    
    // 初始化GeoIP
    if constant.GeoFilterEnabled {
        err := middleware.InitGeoIP(constant.GeoIPDatabasePath)
        if err != nil {
            log.Printf("Warning: Failed to initialize GeoIP: %v", err)
        } else {
            defer middleware.CloseGeoIP()
        }
    }
    
    // ... 路由设置
    router := gin.Default()
    
    // 全局应用地理位置过滤
    router.Use(middleware.GeoFilter())
    
    // ... 其他路由
}
```

---

## 🔧 配置示例

### 示例1：禁止中国大陆访问

```bash
# .env
GEO_FILTER_ENABLED=true
GEO_FILTER_MODE=blacklist
GEO_BLOCKED_COUNTRIES=CN
GEOIP_DATABASE_PATH=data/GeoLite2-Country.mmdb
```

### 示例2：禁止多个国家

```bash
GEO_FILTER_ENABLED=true
GEO_FILTER_MODE=blacklist
GEO_BLOCKED_COUNTRIES=CN,RU,KP,IR
```

### 示例3：仅允许美国和欧盟访问（白名单）

```bash
GEO_FILTER_ENABLED=true
GEO_FILTER_MODE=whitelist
GEO_ALLOWED_COUNTRIES=US,GB,DE,FR,IT,ES,NL,BE,SE,DK,FI
```

---

## 🌍 常用国家代码

| 国家/地区 | ISO代码 | 说明 |
|----------|--------|------|
| 中国大陆 | CN | China |
| 中国香港 | HK | Hong Kong |
| 中国台湾 | TW | Taiwan |
| 中国澳门 | MO | Macao |
| 美国 | US | United States |
| 俄罗斯 | RU | Russia |
| 日本 | JP | Japan |
| 韩国 | KR | Korea |
| 新加坡 | SG | Singapore |
| 德国 | DE | Germany |
| 英国 | GB | United Kingdom |
| 法国 | FR | France |

**完整列表：** https://en.wikipedia.org/wiki/ISO_3166-1_alpha-2

---

## 🎛️ 管理界面设计

### 后台设置界面

```
┌─────────────────────────────────────────┐
│  IP 地理位置访问控制                      │
├─────────────────────────────────────────┤
│  ☑ 启用 IP 地理位置过滤                  │
│                                          │
│  过滤模式：                               │
│  ○ 黑名单模式（禁止特定国家）              │
│  ● 白名单模式（仅允许特定国家）            │
│                                          │
│  国家列表：                               │
│  ┌──────────────────────────────────┐   │
│  │ CN,RU,KP                         │   │
│  └──────────────────────────────────┘   │
│  提示：使用ISO 3166-1 alpha-2代码，       │
│        逗号分隔                          │
│                                          │
│  数据库路径：                             │
│  ┌──────────────────────────────────┐   │
│  │ data/GeoLite2-Country.mmdb       │   │
│  └──────────────────────────────────┘   │
│                                          │
│  [测试IP]  [保存设置]  [更新数据库]       │
└─────────────────────────────────────────┘
```

---

## 🧪 测试功能

### 测试端点

**文件：** `controller/geo_test.go`

```go
// TestGeoIP 测试IP地理位置
func TestGeoIP(c *gin.Context) {
    ip := c.Query("ip")
    if ip == "" {
        ip = middleware.GetRealIP(c)
    }
    
    parsedIP := net.ParseIP(ip)
    if parsedIP == nil {
        common.ApiFail(c, "Invalid IP address")
        return
    }
    
    countryCode, err := middleware.GetCountryCode(parsedIP)
    if err != nil {
        common.ApiFail(c, "GeoIP lookup failed: "+err.Error())
        return
    }
    
    blocked := middleware.IsBlocked(countryCode)
    
    common.ApiSuccess(c, gin.H{
        "ip": ip,
        "country_code": countryCode,
        "blocked": blocked,
        "filter_mode": constant.GeoFilterMode,
        "filter_enabled": constant.GeoFilterEnabled,
    })
}
```

**测试请求：**
```bash
curl http://localhost:3000/api/admin/geo/test?ip=1.1.1.1

# 响应：
{
  "success": true,
  "data": {
    "ip": "1.1.1.1",
    "country_code": "AU",
    "blocked": false,
    "filter_mode": "blacklist",
    "filter_enabled": true
  }
}
```

---

## ⚠️ 注意事项

### 1. IP代理检测

**问题：** 用户可能使用VPN/代理绕过封禁

**解决方案：**
- 检测常见代理IP段
- 集成代理检测服务（需付费）
- 限制匿名代理访问

### 2. 性能优化

**建议：**
- 添加国家代码缓存（减少重复查询）
- 使用内存映射数据库
- 异步更新GeoIP数据库

```go
// 添加缓存
var geoCache = cache.New(5*time.Minute, 10*time.Minute)

func GetCountryCodeCached(ip net.IP) (string, error) {
    ipStr := ip.String()
    if cached, found := geoCache.Get(ipStr); found {
        return cached.(string), nil
    }
    
    code, err := GetCountryCode(ip)
    if err == nil {
        geoCache.Set(ipStr, code, cache.DefaultExpiration)
    }
    return code, err
}
```

### 3. 合规性

**注意：**
- 某些国家/地区禁止基于地理位置的歧视性服务
- 需要在服务条款中说明地理限制
- 提供清晰的错误提示

### 4. 白名单模式风险

**警告：** 白名单模式会阻止所有未列出的国家，包括新国家/地区，谨慎使用。

---

## 📊 性能影响

| 操作 | 耗时 | 影响 |
|------|------|------|
| GeoIP查询 | ~0.1ms | 极低 |
| 缓存命中 | ~0.01ms | 忽略不计 |
| 数据库加载 | ~100ms | 仅启动时 |

**结论：** 对请求延迟影响 < 1ms，可忽略不计。

---

## 🔐 安全建议

1. **限制管理接口：** 仅管理员可修改地理过滤设置
2. **日志记录：** 记录所有被封禁的访问尝试
3. **告警机制：** 异常国家访问激增时告警
4. **定期更新：** 每月更新GeoIP数据库

---

## 📝 实施步骤总结

### 快速启动（5步）

1. ✅ 下载 GeoLite2-Country.mmdb 到 `data/` 目录
2. ✅ 实现 `middleware/geo_filter.go`
3. ✅ 添加环境变量配置
4. ✅ 注册中间件到 `main.go`
5. ✅ 配置 `.env` 启用功能

### 完整实施（推荐）

6. ✅ 实现后台管理界面
7. ✅ 添加测试端点
8. ✅ 实现缓存优化
9. ✅ 添加自动更新脚本
10. ✅ 编写用户文档

---

## 🎯 预期效果

**配置后：**
```bash
# 中国大陆IP访问
curl -H "X-Real-IP: 1.2.3.4" http://yoursite.com/

# 响应：
{
  "success": false,
  "message": "Access denied: Your region is not allowed",
  "error": {
    "code": "GEO_BLOCKED",
    "country": "CN"
  }
}

# 其他国家IP正常访问
curl -H "X-Real-IP: 8.8.8.8" http://yoursite.com/
# 正常响应...
```

---

## 💰 成本

| 项目 | 费用 |
|------|------|
| GeoLite2 免费版 | **免费** |
| MaxMind GeoIP2 付费版 | $50/月（更精确） |
| 存储空间 | ~50MB |
| 性能影响 | < 1ms延迟 |

**推荐：** 先使用免费版，准确率已满足大部分需求。

---

**下一步：** 开始实现代码？还是需要我先创建详细的实现文档？
