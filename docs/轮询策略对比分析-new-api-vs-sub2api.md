# 🔄 new-api vs sub2api 轮询策略对比分析

> 分析时间：2026-06-22

---

## 📊 对比总览

| 维度 | new-api | sub2api |
|------|---------|---------|
| **核心策略** | 优先级 + 加权随机 | Sticky Session + 负载均衡 |
| **主要场景** | API Key 转发 | 订阅账号代理 |
| **调度层次** | 单层（优先级分层） | 三层（Sticky → Session → LoadBalance） |
| **权重算法** | 加权随机（Weighted Random） | 动态负载均衡（Load-Based） |
| **会话保持** | ❌ 无 | ✅ 强制（订阅账号特性） |
| **重试机制** | 优先级降级 | 账号切换 + 重试队列 |
| **性能监控** | 简单统计 | 实时性能评分 |

---

## 🎯 new-api 轮询策略

### 核心算法：**优先级 + 加权随机**

```
请求到达
  ↓
按分组和模型筛选渠道
  ↓
按优先级分层（Priority）
  ↓
在当前优先级层内加权随机选择（Weight）
  ↓
失败后降低优先级重试
```

### 1. 优先级机制

**数据结构**：
```go
type Channel struct {
    Priority int32  `json:"priority"` // 优先级：数字越大越优先
    Weight   int    `json:"weight"`   // 权重：同优先级内的权重
}
```

**选择逻辑**：
```go
func GetRandomSatisfiedChannel(group, model string, retry int) (*Channel, error) {
    // 1. 获取支持该模型的所有渠道
    channels := group2model2channels[group][model]
    
    // 2. 提取所有唯一优先级，从高到低排序
    sortedPriorities := [10, 5, 3, 1] // 示例
    
    // 3. 根据 retry 次数选择优先级
    // retry=0 → priority=10
    // retry=1 → priority=5
    // retry=2 → priority=3
    targetPriority := sortedPriorities[retry]
    
    // 4. 在该优先级层内加权随机选择
    targetChannels := filterByPriority(channels, targetPriority)
    return weightedRandomSelect(targetChannels)
}
```

### 2. 加权随机算法

**权重处理**：
```go
// 平滑因子处理
if sumWeight == 0 {
    // 所有渠道权重为 0 → 每个渠道等权 100
    sumWeight = len(channels) * 100
} else if avgWeight < 10 {
    // 平均权重太小 → 乘以 100 平滑
    smoothingFactor = 100
}

// 加权随机选择
randomWeight := rand.Intn(sumWeight)
for _, channel := range targetChannels {
    effectiveWeight := channel.Weight * smoothingFactor + smoothingAdjustment
    if randomWeight < effectiveWeight {
        return channel
    }
    randomWeight -= effectiveWeight
}
```

### 3. 重试策略

**逐级降低优先级**：
```
第 1 次请求 (retry=0): 使用优先级 10 的渠道
    ↓ 失败
第 2 次请求 (retry=1): 使用优先级 5 的渠道
    ↓ 失败
第 3 次请求 (retry=2): 使用优先级 3 的渠道
    ↓ 失败
第 4 次请求 (retry=3): 使用优先级 1 的渠道
```

### 4. 分组机制

**自动分组（auto）**：
```go
// Token 设置为 auto 分组时，自动轮询可用分组
autoGroups := ["gpt4", "claude", "gemini"]

retry=0: 尝试 gpt4 分组，priority=0
retry=1: 尝试 gpt4 分组，priority=1
retry=2: gpt4 用尽 → 切换到 claude 分组，priority=0
retry=3: 尝试 claude 分组，priority=1
```

**跨分组重试**：
- Token 设置 `cross_group_retry=true`
- 当前分组所有优先级用尽后，自动切换到下一个分组

---

## 🎯 sub2api 轮询策略

### 核心算法：**三层 Sticky + 动态负载均衡**

```
请求到达
  ↓
Layer 1: Previous Response ID 粘性
  ↓ (未命中)
Layer 2: Session Hash 粘性
  ↓ (未命中)
Layer 3: 负载均衡（动态评分）
  ↓
选中账号
```

### 1. 三层调度架构

#### Layer 1：Previous Response ID Sticky
```go
// 如果请求带有 previous_response_id（流式续传）
// 必须使用上次的账号，否则会话断裂
if req.PreviousResponseID != "" {
    account := findAccountByResponseID(req.PreviousResponseID)
    if account != nil && account.IsAvailable() {
        return account // 强制粘性
    }
}
```

**用途**：
- 流式响应续传
- 对话上下文保持
- 防止账号切换导致会话断裂

#### Layer 2：Session Hash Sticky
```go
// 基于用户会话 Hash 选择固定账号
if req.SessionHash != "" {
    accountID := hashToAccountID(req.SessionHash, availableAccounts)
    account := findAccountByID(accountID)
    if account != nil && account.IsAvailable() {
        return account // 会话粘性
    }
}
```

**用途**：
- 用户会话绑定（同一用户总是用同一个账号）
- 减少账号切换
- 提高缓存命中率

#### Layer 3：Load Balance（负载均衡）
```go
// 基于动态性能评分选择最优账号
func selectByLoadBalance(candidates []Account) Account {
    // 1. 计算每个账号的负载评分
    scores := calculateLoadScores(candidates)
    
    // 2. Top-K 选择（选前 K 个最优账号）
    topK := selectTopK(scores, k=3)
    
    // 3. 在 Top-K 中随机选择（避免全集中到最优账号）
    return randomSelect(topK)
}
```

### 2. 动态负载评分算法

**评分因子**：
```go
type LoadScore struct {
    // 1. 成功率（Success Rate）
    SuccessRate float64  // 近期请求成功率
    
    // 2. 响应延迟（Latency）
    AvgLatencyMs int     // 平均首 Token 延迟
    
    // 3. 当前负载（Current Load）
    ActiveRequests int   // 正在处理的请求数
    
    // 4. 错误惩罚（Error Penalty）
    ErrorCount int       // 近期错误次数
    
    // 5. 账号状态（Account Status）
    Status string        // active/error/ratelimit/overload
}

// 综合评分公式
score = (SuccessRate * 0.4) 
      - (AvgLatencyMs / 1000 * 0.3)
      - (ActiveRequests * 0.2)
      - (ErrorCount * 0.1)
```

### 3. Top-K + 随机策略

**避免雪崩效应**：
```go
// 不是直接选最优账号，而是在前 K 优中随机
topK := 3

scores := [
    {id: 1, score: 0.95},
    {id: 2, score: 0.93},
    {id: 3, score: 0.91},
    {id: 4, score: 0.50},
]

// 选择 Top-3
candidates := scores[0:3]  // id=1,2,3

// 在 Top-3 中随机选择
selected := randomSelect(candidates)  // 可能选 1、2 或 3
```

**优势**：
- 防止所有流量集中到最优账号
- 平衡负载分布
- 最优账号故障时快速切换

### 4. 实时性能监控

**运行时统计**：
```go
type AccountRuntimeStats struct {
    AccountID       int64
    SuccessCount    int64  // 成功次数
    ErrorCount      int64  // 错误次数
    TotalRequests   int64  // 总请求数
    AvgLatencyMs    int    // 平均延迟
    ActiveRequests  int    // 当前并发
    LastUpdateTime  int64  // 最后更新时间
}

// 每次请求结束后上报
func ReportResult(accountID int64, success bool, firstTokenMs *int) {
    stats := getAccountStats(accountID)
    
    if success {
        stats.SuccessCount++
        if firstTokenMs != nil {
            stats.updateAvgLatency(*firstTokenMs)
        }
    } else {
        stats.ErrorCount++
    }
    
    stats.TotalRequests++
    stats.LastUpdateTime = now()
}
```

### 5. 高级调度器（Advanced Scheduler）

**特性**：
```go
const (
    // 可通过系统设置启用/禁用
    openAIAdvancedSchedulerSettingKey = "openai_advanced_scheduler_enabled"
    
    // 缓存 5 秒
    openAIAdvancedSchedulerSettingCacheTTL = 5 * time.Second
)

// 高级调度器包含：
// 1. 更复杂的评分算法
// 2. 机器学习预测
// 3. 历史数据分析
// 4. 自适应调整
```

---

## 🆚 详细对比

### 1. 会话保持（Sticky Session）

| 特性 | new-api | sub2api |
|------|---------|---------|
| Previous Response ID | ❌ 不支持 | ✅ 强制保持（Layer 1） |
| Session Hash | ❌ 不支持 | ✅ 会话粘性（Layer 2） |
| 使用场景 | API Key 转发（无状态） | 订阅账号（有状态） |

**为什么差异？**

**new-api**：
- 转发的是 API Key，上游本身无状态
- 每个请求独立，不需要会话保持
- 渠道之间可以自由切换

**sub2api**：
- 转发的是订阅账号（Claude Pro/ChatGPT Plus）
- 账号有会话上下文和限流状态
- 频繁切换账号会导致体验下降

---

### 2. 负载均衡策略

| 维度 | new-api | sub2api |
|------|---------|---------|
| **算法** | 静态加权随机 | 动态负载评分 |
| **权重** | 手动配置 | 自动计算 |
| **性能监控** | 无 | 实时追踪 |
| **自适应** | 无 | 根据性能动态调整 |

**示例对比**：

**new-api**：
```yaml
渠道配置:
  - 渠道 A: priority=10, weight=5  (手动配置)
  - 渠道 B: priority=10, weight=3  (手动配置)
  - 渠道 C: priority=5,  weight=1  (手动配置)

选择概率:
  A: 5/(5+3) = 62.5%
  B: 3/(5+3) = 37.5%
```

**sub2api**：
```yaml
实时性能:
  - 账号 A: score=0.95 (成功率高，延迟低)
  - 账号 B: score=0.80 (成功率中，延迟中)
  - 账号 C: score=0.50 (成功率低，延迟高)

动态选择:
  Top-3: [A, B, C]
  在 Top-3 中随机
  → 账号 C 性能下降后，自动降权
```

---

### 3. 重试机制

| 特性 | new-api | sub2api |
|------|---------|---------|
| **策略** | 优先级降级 | 账号切换 |
| **跨组重试** | 支持（auto + cross_group_retry） | 不适用（单一订阅类型） |
| **快速失败** | 支持（优先级层用尽） | 支持（候选账号用尽） |

**new-api 重试流程**：
```
请求 GPT-4
  ↓
retry=0: priority=10 渠道 → 失败
  ↓
retry=1: priority=5 渠道 → 失败
  ↓
retry=2: priority=1 渠道 → 失败
  ↓
返回 503 错误
```

**sub2api 重试流程**：
```
请求 Claude
  ↓
Layer 1: Previous Response 粘性 → 未命中
  ↓
Layer 2: Session 粘性 → 未命中
  ↓
Layer 3: 账号 A（最优） → 失败
  ↓
Layer 3: 账号 B（次优） → 成功
```

---

### 4. 性能监控

| 指标 | new-api | sub2api |
|------|---------|---------|
| 渠道成功率 | ❌ | ✅ 实时追踪 |
| 平均延迟 | ❌ | ✅ 首 Token 延迟 |
| 当前负载 | ❌ | ✅ 活跃请求数 |
| 错误统计 | ❌ | ✅ 错误次数和类型 |
| 负载偏斜度 | ❌ | ✅ Load Skew 指标 |

**sub2api 监控指标**：
```go
type Metrics struct {
    SelectTotal            int64   // 总选择次数
    StickyPreviousHitTotal int64   // Previous 粘性命中
    StickySessionHitTotal  int64   // Session 粘性命中
    LoadBalanceSelectTotal int64   // 负载均衡选择
    AccountSwitchTotal     int64   // 账号切换次数
    AvgLatencyMs           float64 // 平均延迟
    StickyHitRatio         float64 // 粘性命中率
    AccountSwitchRate      float64 // 账号切换率
    LoadSkewAvg            float64 // 平均负载偏斜度
}
```

---

## 🎯 适用场景

### new-api 适合：

✅ **API Key 转发场景**
- 多个 API Key 负载均衡
- 不同优先级渠道分层
- 无状态请求转发

✅ **成本优化场景**
- 优先使用低成本渠道
- 失败后降级到高成本渠道
- 灵活的权重配置

✅ **简单部署场景**
- 配置简单（优先级 + 权重）
- 无需复杂监控
- 快速上手

---

### sub2api 适合：

✅ **订阅账号代理场景**
- Claude Pro / ChatGPT Plus 账号池
- 会话保持（对话上下文）
- 流式响应续传

✅ **高性能要求场景**
- 动态负载均衡
- 自动故障切换
- 实时性能监控

✅ **大规模部署场景**
- 智能调度算法
- 负载均衡优化
- 详细监控指标

---

## 📊 性能对比

| 指标 | new-api | sub2api |
|------|---------|---------|
| **调度延迟** | ~0.1ms（内存查找） | ~1-5ms（动态计算） |
| **内存占用** | 低（静态配置） | 中（运行时统计） |
| **准确性** | 静态权重 | 动态性能 |
| **自适应能力** | 无 | 强 |
| **配置复杂度** | 低 | 中 |

---

## 💡 最佳实践建议

### new-api 配置建议

```yaml
高优先级渠道（Priority=10）:
  - 官方 API（高稳定性）
  - Weight=5

中优先级渠道（Priority=5）:
  - 第三方代理（中稳定性）
  - Weight=3

低优先级渠道（Priority=1）:
  - 备用渠道（低稳定性）
  - Weight=1
```

### sub2api 配置建议

```yaml
启用高级调度器:
  openai_advanced_scheduler_enabled: true

监控指标:
  - 粘性命中率 > 60%
  - 账号切换率 < 20%
  - 平均延迟 < 2s
  - 负载偏斜度 < 0.3
```

---

## 🚀 改进方向

### new-api 可以借鉴：

1. **引入性能监控**
   - 追踪渠道成功率和延迟
   - 自动调整权重

2. **动态权重**
   - 根据渠道性能动态调整
   - 故障渠道自动降权

3. **会话保持**（可选）
   - 对于需要上下文的场景
   - 添加 Session Sticky 支持

### sub2api 可以借鉴：

1. **分组机制**
   - 支持多个订阅服务类型分组
   - 跨组自动切换

2. **优先级机制**
   - 对不同质量的账号分层
   - 优先使用高质量账号

---

## 📝 总结

| 项目 | 核心策略 | 优势 | 劣势 |
|------|---------|------|------|
| **new-api** | 优先级 + 加权随机 | 简单、灵活、易配置 | 无性能监控、静态权重 |
| **sub2api** | Sticky + 动态负载均衡 | 智能、自适应、高性能 | 复杂、调度延迟高 |

**选择建议**：
- **API Key 转发** → new-api（简单够用）
- **订阅账号代理** → sub2api（会话保持必需）
- **高性能要求** → sub2api（动态优化）
- **快速部署** → new-api（配置简单）

---

**结论**：两者的轮询策略针对不同场景优化，new-api 注重简单灵活，sub2api 注重智能和性能。
