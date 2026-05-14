# 支付宝付款链自测报告

## 1. 结论

本次自测确认：

- `new-api` 的支付宝充值入口可以正常走到后端 `RequestEpay`
- 后端可以根据 `payment_provider_instances` 中的 `epay` provider 为 `alipay` 生成支付跳转 URL 与签名参数
- 订单会以 `pending` 状态写入 `top_ups`
- 模拟易支付成功回调后，订单状态会更新为 `success`，并为用户增加额度

本次未覆盖：

- 真实支付宝扫码/收银台支付
- 真实第三方易支付网关联通性
- 真实异步回调从外部网关回打本服务

原因：当前环境数据库中不存在可用的真实商户配置，本次使用临时测试 provider 和本地模拟回调完成链路验证。

## 2. 测试时间与环境

- 时间：`2026-05-13 17:13:30 +0800`
- 服务启动方式：`PORT=31001 GOCACHE=/private/tmp/new-api-go-build-cache go run .`
- 数据库：本机 MySQL，库名 `new_api`
- 测试用户：`users.id = 2`
- 认证方式：`Authorization: Bearer codex-test-token-20260513` + `New-Api-User: 2`

## 3. 测试前置

为避免依赖真实商户，本次临时注入了一个测试 `epay` provider：

```json
{
  "provider_key": "epay",
  "name": "Codex Alipay Chain Test",
  "config": {
    "pid": "test-pid-1001",
    "pkey": "test-key-1001",
    "apiBase": "https://pay.example.com"
  },
  "supported_types": "alipay,wxpay",
  "enabled": true,
  "payment_mode": "qrcode"
}
```

同时临时写入：

- `payment_visible_method_alipay_source = easypay_alipay`
- `payment_visible_method_alipay_enabled = true`

## 4. 测试步骤

### 4.1 启动服务

服务启动成功，日志出现：

```text
New API v0.0.0 started
Local: http://localhost:31001/
```

### 4.2 查询充值配置

请求：

```bash
curl -sS \
  -H 'Authorization: Bearer codex-test-token-20260513' \
  -H 'New-Api-User: 2' \
  http://127.0.0.1:31001/api/user/topup/info
```

结果：

- `success = true`
- `enable_online_topup = true`
- `pay_methods` 包含 `alipay`

说明前端充值页可以展示支付宝入口。

### 4.3 发起支付宝充值请求

请求：

```bash
curl -sS -X POST \
  -H 'Content-Type: application/json' \
  -H 'Authorization: Bearer codex-test-token-20260513' \
  -H 'New-Api-User: 2' \
  -d '{"amount":50,"payment_method":"alipay"}' \
  http://127.0.0.1:31001/api/user/pay
```

返回：

```json
{
  "message": "success",
  "url": "https://pay.example.com/submit.php",
  "data": {
    "device": "pc",
    "money": "365.00",
    "name": "TUC50",
    "notify_url": "https://54lb.com/api/user/epay/notify",
    "out_trade_no": "USR2NOA2jRpQ1778663475",
    "pid": "test-pid-1001",
    "return_url": "https://54lb.com/console/log",
    "sign": "cbc028531131ad880c96ec107270496c",
    "sign_type": "MD5",
    "type": "alipay"
  }
}
```

说明：

- 后端已经按支付宝方式生成了易支付跳转地址与签名参数
- 这一步就是前端点击“支付宝充值”后真正提交表单的数据来源

### 4.4 检查订单落库

数据库查询到新增记录：

```json
{
  "user_id": 2,
  "amount": 50,
  "money": 365,
  "trade_no": "USR2NOA2jRpQ1778663475",
  "payment_method": "alipay",
  "payment_provider": "epay",
  "status": "pending"
}
```

说明订单创建链路正常。

### 4.5 模拟易支付成功回调

使用相同 `pkey` 生成 MD5 签名后，向 `/api/user/epay/notify` 发送成功回调：

```bash
curl -sS -X POST \
  -H 'Content-Type: application/x-www-form-urlencoded' \
  --data 'money=365.00&name=TUC50&out_trade_no=USR2NOA2jRpQ1778663475&pid=test-pid-1001&trade_no=TESTTRADE123456&trade_status=TRADE_SUCCESS&type=alipay&sign=5b1df030bf4548064a9230eb76920cac&sign_type=MD5' \
  http://127.0.0.1:31001/api/user/epay/notify
```

返回：

```text
success
```

服务日志显示：

```text
易支付 webhook 验签成功
易支付 充值成功 trade_no=USR2NOA2jRpQ1778663475 user_id=2 quota_to_add=25000000
```

### 4.6 检查回调后状态

回调后数据库状态：

- `top_ups.status = success`
- 用户 `quota` 从 `88484675` 增加到 `113484675`

说明回调处理、订单完成、额度发放链路正常。

## 5. 观察项

本次最初发现一个实现细节：

- `EpayNotify` 成功后会把 `top_ups.status` 更新为 `success`
- 但 `top_ups.complete_time` 仍为 `0`

这不会阻塞充值成功，但会导致“完成时间”字段不准确。该问题已在 2026-05-14 的回调事务化改造中修正：

- 支付宝官方回调和易支付回调只在订单事务完成后返回 `success`
- 事务内完成订单锁定、金额校验、状态更新、额度增加和 `complete_time` 写入
- 金额不一致或本地入账失败时返回 `fail`，让支付网关重试

相关代码位于：

- [controller/topup.go](/Users/libo/Work/projects/code/tools/new-api/controller/topup.go)
- [model/topup.go](/Users/libo/Work/projects/code/tools/new-api/model/topup.go)

## 6. 清理结果

测试完成后已清理：

- 临时 `payment_provider_instances` 记录
- 临时 `payment_visible_method_alipay_*` options
- 测试用户临时 `access_token`
- 测试订单
- 测试充值日志
- 测试期间增加的用户额度

清理后确认：

- 测试 provider 数量：`0`
- 测试订单数量：`0`
- 用户 `id=2` 的 `quota` 已恢复为 `88484675`
- 用户 `id=2` 的 `access_token` 已恢复为 `NULL`

## 7. 最终判断

如果页面上的支付宝按钮配置为：

- source：`easypay_alipay`
- enabled：`true`

并且存在一个可用的 `epay` provider，那么当前代码链已经可以：

1. 展示支付宝充值入口
2. 发起充值请求
3. 生成第三方支付跳转参数
4. 创建待支付订单
5. 接收成功回调并完成充值

当前仍不能据此证明“真实支付宝付款一定可用”，因为真实付款还取决于外部易支付网关、商户参数、回调域名与公网可达性。
