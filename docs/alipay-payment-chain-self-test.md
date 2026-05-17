# 官方支付宝充值链路自测指南

> 本文档专门覆盖**官方支付宝直连**（`PaymentProviderAlipay`，`source = official_alipay`）的端到端验证，不包含 EasyPay 中转的支付宝路径（后者由 `EpayNotify` 处理，与本链路解耦）。

## 1. 适用范围

| 维度 | 内容 |
|---|---|
| 后端入口 | `controller.requestOfficialAlipayTopup` |
| 异步回调 | `controller.AlipayNotify`（路由 `POST /api/user/alipay/notify`） |
| 同步返回 | `system_setting.ServerAddress + /console/topup`（前端 toast/轮询，非鉴权来源） |
| Provider 后端 key | `model.PaymentProviderAlipay = "alipay"` |
| 前端 source 选项 | `official_alipay` |
| SDK | 自研 `service.AlipayClient`（RSA2 + PKCS#8/PKCS#1） |

## 2. 自测前置

### 2.1 沙箱准备

1. 在 [支付宝开放平台沙箱](https://open.alipay.com/develop/sandbox/app) 申请沙箱应用，获取：
   - `APPID`（沙箱版）
   - 商户应用私钥（PKCS#8 或 PKCS#1）
   - **支付宝公钥**（注意：是支付宝公钥，不是应用公钥）
   - 商户 PID（`seller_id`）
2. 沙箱网关 URL：`https://openapi.alipaydev.com/gateway.do`
3. 沙箱买家账号：从沙箱后台「沙箱账号 → 买家账号」复制。

### 2.2 服务侧准备

设置回调可达地址：

```bash
# operation_setting.CustomCallbackAddress 或 system_setting.ServerAddress
# 必须是公网可达且支持 HTTPS 的域名（或内网穿透）
export SERVER_ADDRESS="https://your-domain.com"
```

确认数据库迁移已应用：

```bash
go run . migrate    # 或正常启动一次，AutoMigrate 会自动 ADD COLUMN provider_id 到 top_ups
```

检查列存在（任一 DB）：

```sql
-- SQLite
PRAGMA table_info(top_ups);  -- 应包含 provider_id
-- MySQL
SHOW COLUMNS FROM top_ups LIKE 'provider_id';
-- PostgreSQL
SELECT column_name FROM information_schema.columns
 WHERE table_name = 'top_ups' AND column_name = 'provider_id';
```

### 2.3 创建 Provider 实例

通过管理后台「系统设置 → 集成 → 支付提供商」新增 Alipay Direct 实例，JSON 配置示例：

```json
{
  "appId": "2021000000000000",
  "privateKey": "MIIEvQIBADANBgkqhki...（PKCS#8 私钥，可直接粘贴裸 base64 也可粘贴完整 PEM）",
  "publicKey":  "MIIBIjANBgkqhki...（支付宝公钥）",
  "sellerId":   "2088000000000001",
  "gatewayUrl": "https://openapi.alipaydev.com/gateway.do"
}
```

字段说明：

| 字段 | 必填 | 说明 |
|---|---|---|
| `appId` | ✅ | 支付宝开放平台 APPID |
| `privateKey` | ✅ | 商户应用 RSA2 私钥；支持 PKCS#1/PKCS#8，PEM/裸 base64 自动识别 |
| `publicKey` | ✅ | **支付宝公钥**（不是应用公钥） |
| `sellerId` | ⚠️ 强烈建议 | 商户 PID；填了之后回调会校验 `seller_id` 是否匹配，防止其他商户密钥伪造完成本商户订单 |
| `gatewayUrl` | ⚠️ 沙箱必填 | 默认生产环境 `https://openapi.alipay.com/gateway.do`，沙箱填 `https://openapi.alipaydev.com/gateway.do` |

启用后，进入「系统设置 → 集成 → 支付」，将「支付宝来源」选为 `Official Alipay`，并开启「支付宝可见」。

## 3. 端到端自测步骤

### 3.1 拉起支付

```bash
curl -sS -X POST "https://your-domain.com/api/user/pay" \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer <USER_ACCESS_TOKEN>' \
  -H 'New-Api-User: <USER_ID>' \
  -d '{"amount":1,"payment_method":"alipay"}'
```

期望响应：

```json
{
  "message": "success",
  "url": "https://openapi.alipaydev.com/gateway.do",
  "data": {
    "app_id": "2021000000000000",
    "method": "alipay.trade.page.pay",
    "sign_type": "RSA2",
    "sign": "...base64...",
    "biz_content": "{\"out_trade_no\":\"USR...\",\"product_code\":\"FAST_INSTANT_TRADE_PAY\",\"total_amount\":\"...\",\"subject\":\"TUC1\"}",
    "notify_url": "https://your-domain.com/api/user/alipay/notify",
    "return_url": "https://your-domain.com/console/topup",
    "timestamp": "..."
  }
}
```

校验点：

- `url` 必须是配置的 `gatewayUrl`（沙箱时为 `*alipaydev*`）。
- `notify_url` 和 `return_url` 必须可公网访问；本地开发用 `ngrok`/`cloudflare tunnel` 暴露。
- 同一时刻 DB 应已写入 `top_ups` 行，`status='pending'`、`provider_id=<刚才创建的 provider.Id>`、`payment_provider='alipay'`。

```sql
SELECT id, trade_no, user_id, money, status, provider_id, payment_provider
  FROM top_ups
 ORDER BY id DESC LIMIT 1;
```

### 3.2 浏览器完成支付

将上一步 `data` 中的所有字段拼成 form，POST 到 `url`：

```html
<form method="POST" action="https://openapi.alipaydev.com/gateway.do">
  <input name="app_id"      value="..."/>
  <input name="method"      value="alipay.trade.page.pay"/>
  <input name="sign_type"   value="RSA2"/>
  <input name="sign"        value="..."/>
  <input name="biz_content" value='{"out_trade_no":"...","product_code":"FAST_INSTANT_TRADE_PAY","total_amount":"1.00","subject":"TUC1"}'/>
  <input name="notify_url"  value="https://your-domain.com/api/user/alipay/notify"/>
  <input name="return_url"  value="https://your-domain.com/console/topup"/>
  <input name="charset"     value="utf-8"/>
  <input name="format"      value="JSON"/>
  <input name="timestamp"   value="..."/>
  <input name="version"     value="1.0"/>
  <button type="submit">Pay</button>
</form>
```

或更简单：前端的「充值」按钮已经自动生成上述 form 并提交。

用沙箱买家账号扫码 / 登录完成支付。

### 3.3 验证异步回调

支付完成后，支付宝沙箱会向 `notify_url` POST 一份 form-urlencoded 通知。`AlipayNotify` 处理顺序：

1. **解析 form** — 失败返回 `fail`
2. **`app_id` 路由到 provider** — 找不到返回 `fail`
3. **RSA2 验签** — 验签失败返回 `fail`
4. **`seller_id` 白名单**（仅当 provider 配置了 `sellerId`）— 不匹配返回 `fail`
5. **订单归属校验** — `top_ups.provider_id != provider.Id` 时返回 `fail`
6. **`trade_status`** — 非 `TRADE_SUCCESS`/`TRADE_FINISHED` 返回 `success` 但不入账
7. **`CompleteTopUpPayment` 事务**：
   - 行锁 `FOR UPDATE`
   - 金额精确匹配（保留 2 位小数）
   - 状态 = `success` 时幂等返回 `success`
   - 增加用户 quota + 记录 topup log
8. 写 `success` 文本响应

校验：

```sql
SELECT id, trade_no, status, complete_time, provider_id
  FROM top_ups WHERE trade_no = '<刚才的订单号>';

SELECT id, username, quota FROM users WHERE id = <USER_ID>;
```

期望：`status='success'`、`complete_time > 0`、用户 `quota` 增加对应额度。

### 3.4 异常场景验证（强烈建议手工触发）

| 场景 | 操作 | 期望 |
|---|---|---|
| 重复通知 | 用 curl 重复 POST 同一 form | 第二次 → 返回 `success`，DB 不再变更，日志输出 "重复通知已忽略" |
| 错误签名 | 篡改任一 form 字段后重发 | 返回 `fail` |
| 错误 seller_id | 在 `sellerId` 已配的前提下改 form 的 `seller_id` | 返回 `fail`（注意签名仍要有效；可改用受控的测试 provider） |
| 金额不一致 | 改 form 的 `total_amount` | 返回 `fail`，订单状态保持 `pending` |
| 跨 provider 伪造 | 用 provider B 的密钥签名，但 form 中 `out_trade_no` 是 provider A 创建的订单 | 返回 `fail`（订单归属不匹配） |

## 4. 自动化测试

仓库内置 5 个相关单元测试，跑：

```bash
go test ./service/...    -run TestAlipay         -v
go test ./controller/... -run TestAlipay         -v
```

覆盖：

- `TestBuildPagePayParamsReturnsGatewayForm` — 拉起支付 form 结构 + 签名
- `TestVerifyNotificationAcceptsValidRSA2Signature` — 验签正向
- `TestBuildPagePayParamsUsesCustomGatewayURL` — 沙箱网关覆盖
- `TestNewAlipayClientDefaultsToProductionGateway` — 默认生产网关
- `TestRequestOfficialAlipayTopupReturnsGatewayForm` — controller 创建订单
- `TestAlipayNotifyCompletesPendingTopUp` — 回调完成订单 + 增加 quota
- `TestAlipayNotifyRejectsAmountMismatch` — 金额不一致拒绝
- `TestAlipayNotifyRejectsProviderOwnershipMismatch` — **跨 provider 伪造防御**
- `TestAlipayNotifyRejectsSellerIdMismatch` — **seller_id 白名单**
- `TestTopupReturnURLUsesConsoleTopupPath` — 回调 URL 拼装

## 5. 上线 Checklist

- [ ] 沙箱完成 3.1 ~ 3.4 全流程
- [ ] 切换到生产 `gatewayUrl`（或留空），重新跑 3.1 ~ 3.3 一次（最小金额）
- [ ] 监控异步通知响应码 200，文本严格为 `success` / `fail`
- [ ] DB 中 `top_ups` 全部带 `provider_id`（新订单），旧订单可逐步回填
- [ ] 配置告警：30 分钟未结算的 `pending` 订单（指示通知丢失）
- [ ] 检查 `payment_provider_instances.config` 的私钥未泄漏到任何日志输出
- [ ] 前端「微信支付来源」下拉**不应**出现 `Official WeChat Pay`（官方微信支付通道未实现）

## 6. 已知限制

| 项 | 说明 | 后续计划 |
|---|---|---|
| 无 `alipay.trade.query` 主动查询 | 通知丢失时订单永久 `pending`，只能管理员手动 `AdminCompleteTopUp` 补单 | 后续版本加定时任务 |
| 无 `alipay.trade.close` | 长期 pending 订单不会自动过期 | 同上 |
| 无退款 API | `RefundEnabled` 列存在但未读取 | 后续版本接入 `alipay.trade.refund` |
| 官方微信支付 | UI 选项已下线；后端常量保留以兼容旧数据，但 `ProviderKeyForVisibleMethodSource` 路由到 `wxpay` 时无 handler 处理 | 后续版本实现 |

## 7. 故障排查

| 现象 | 可能原因 | 排查 |
|---|---|---|
| 拉起返回 "拉起支付失败" | provider 配置中 RSA 私钥格式错误 | 检查 `privateKey` 字段，必须能用 `openssl rsa -in key.pem -check` 验证 |
| 拉起返回 "当前管理员未配置支付信息" | provider 未启用或未匹配 | 检查 `payment_provider_instances` 中 `enabled=true` 且 `provider_key='alipay'` |
| 回调 `fail` 但日志显示 "验签失败" | `publicKey` 配置成了「应用公钥」而非「支付宝公钥」 | 重新从支付宝平台复制**支付宝公钥** |
| 回调 `fail` 日志显示 "provider 不匹配" | 订单创建后切换了 provider 启用状态 | 不要修改正在使用的 provider；新增 provider 而非替换 |
| 回调 `fail` 日志显示 "seller_id 不匹配" | provider 配的 `sellerId` 与支付宝实际推送的不一致 | 在沙箱后台确认 PID，更新 provider 配置 |
| 回调 `fail` 日志显示 "金额解析失败" | 支付宝以非数字格式回传 `total_amount`（极少见） | 检查原始 form，必要时联系支付宝技术支持 |

---

**编写时间**：2026-05-17  
**适用代码版本**：`07a756f4` 之后，本次「MVP 上线包」修复（C1+C2+C3+沙箱网关）合入后
