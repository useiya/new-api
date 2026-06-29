# 套餐分组限制方案

## 背景

当前系统中，用户的分组（group）决定了可以访问哪些渠道，但套餐购买后只是修改了用户分组标签，并未限制用户只能使用套餐对应的渠道分组。

**需求**：
- 购买套餐的用户，默认只能使用套餐对应的渠道分组（如 GPT 套餐 → 只能走 GPT 分组）
- 纯充值用户可以使用所有分组
- 同时拥有套餐和余额的用户，由用户自己选择使用哪种模式

---

## 现有机制梳理

### 分组控制入口

所有分组权限判断都经过 `service.GetUserUsableGroups(userGroup string)`，调用点有三处：

| 文件 | 用途 |
|---|---|
| `middleware/auth.go` | Token 认证时校验 token.group 是否在用户可用范围内 |
| `controller/group.go` | 返回用户可选分组列表（前端展示） |
| `controller/pricing.go` | 返回定价页可见分组和模型 |

### 套餐与余额的关系

两者完全独立：

- **余额**：存在 `users.quota`，充值增加，无有效期
- **套餐额度**：存在 `user_subscriptions.amount_used / amount_total`，有有效期，可配置按周期重置

每次请求按用户设置的**计费偏好**（`BillingPreference`）决定扣哪个：

```
subscription_first（默认）→ 先扣套餐，套餐用完扣余额
subscription_only         → 只扣套餐
wallet_first              → 先扣余额，余额用完扣套餐
wallet_only               → 只扣余额
```

### 套餐购买后的用户状态变化

购买完成时（`CreateUserSubscriptionFromPlanTx`）：
1. 将用户 `group` 改为套餐的 `upgrade_group`（如 GPT）
2. 记录原始分组到 `prev_user_group`（套餐到期后恢复）
3. 写入 `user_subscriptions` 记录（status=active）

---

## 实施方案

### 核心思路

在 `GetUserUsableGroups` 的基础上增加新函数，引入用户维度的分组模式控制：

```
有活跃套餐 AND 用户选择了「套餐模式」→ 只返回套餐对应的分组
否则                                  → 返回全部可用分组（原有逻辑）
```

### 新增字段：GroupMode

在用户设置（`UserSetting`）中增加 `group_mode` 字段：

| 值 | 说明 |
|---|---|
| `subscription`（默认） | 有活跃套餐时，只能使用套餐分组 |
| `all` | 无限制，可使用所有分组（适合同时有套餐和余额的用户） |

用户有活跃套餐时默认为 `subscription`，可在设置页手动切换为 `all`。

---

## 改动清单

### 1. `dto/user_settings.go`

新增 `GroupMode` 字段：

```go
type UserSetting struct {
    // ...existing fields...
    GroupMode         string `json:"group_mode"`          // "subscription" | "all"
}
```

### 2. `model/subscription.go`

新增查询函数，获取用户活跃套餐对应的所有分组：

```go
// GetActiveUserSubscriptionGroups 返回用户所有活跃套餐的 upgrade_group 列表
// 只返回 upgrade_group 非空的套餐分组
func GetActiveUserSubscriptionGroups(userId int) ([]string, error)
```

实现：查询 `user_subscriptions` 表，条件为 `user_id=? AND status='active' AND end_time>now AND upgrade_group<>''`，返回 distinct upgrade_group 列表。

### 3. `service/group.go`

新增函数，替代原 `GetUserUsableGroups` 的三个调用点：

```go
// GetUserUsableGroupsWithId 根据用户 ID、用户分组、用户设置返回可用分组。
// - 用户有活跃套餐 且 GroupMode 为 "subscription"（或未设置）→ 只返回套餐分组
// - 否则 → 走原有 GetUserUsableGroups 逻辑
func GetUserUsableGroupsWithId(userId int, userGroup string, setting dto.UserSetting) map[string]string
```

逻辑伪代码：

```
if userId > 0 AND groupMode != "all":
    subscriptionGroups = GetActiveUserSubscriptionGroups(userId)
    if len(subscriptionGroups) > 0:
        return subscriptionGroups（只含套餐分组）

return GetUserUsableGroups(userGroup)（原有逻辑）
```

### 4. 三个调用点替换

**`middleware/auth.go`**

```go
// 原来
service.GetUserUsableGroups(userGroup)[tokenGroup]

// 改为（token.UserId 和 userSetting 在此上下文中可获取）
service.GetUserUsableGroupsWithId(token.UserId, userGroup, userSetting)[tokenGroup]
```

**`controller/group.go`**

```go
// 原来
service.GetUserUsableGroups(userGroup)

// 改为
service.GetUserUsableGroupsWithId(userId, userGroup, userSetting)
```

**`controller/pricing.go`**

```go
// 原来
service.GetUserUsableGroups(group)

// 改为
service.GetUserUsableGroupsWithId(userIdInt, group, userSetting)
```

### 5. 前端：用户设置页

在用户设置的计费相关区域，增加分组模式切换：

- 仅当用户有活跃套餐时展示此选项
- 默认选中「套餐模式」
- 提示文案：「套餐模式下，请求只会走套餐对应的渠道分组；切换为全部模式后可使用所有分组，余额和套餐均可消费」

---

## 边界情况说明

| 场景 | 行为 |
|---|---|
| 用户有多个不同分组的套餐（GPT + CC） | 返回 GPT 和 CC 两个分组，均可用 |
| 套餐到期，用户分组自动回退 | 无活跃套餐，走原有全部分组逻辑 |
| 用户选了 `all` 模式 | 无论有无套餐，始终返回全部分组 |
| 未登录用户 / userId=0 | 走原有逻辑，不做套餐限制 |
| 套餐 `upgrade_group` 为空 | 该套餐不计入分组限制 |

---

## 不需要改动的部分

- 计费逻辑（`BillingSession`、`FundingSource`）完全不变
- 套餐配额消耗逻辑不变
- 管理员后台分组配置不变
- `UserUsableGroups` 全局配置不变（仍作为底层白名单）
