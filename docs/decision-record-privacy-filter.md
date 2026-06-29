# 决策记录：暂缓接入 privacy-filter

- **日期**：2026-06-28
- **状态**：暂缓
- **决策类型**：安全/隐私能力评估
- **适用项目**：`new-api`

## 1. 背景

评估了开源项目 `packyme/privacy-filter` 是否适合集成到 `new-api`。

该项目的核心能力是：

- 文本数据脱敏
- PII（邮箱、手机号、身份证、银行卡、IP）识别与替换
- 密钥/凭证类敏感信息清洗

其适用场景主要是：

- LLM 网关
- 日志系统
- 向第三方模型发送请求前的正文清洗
- 降低敏感数据外发风险

## 2. 当前结论

**当前阶段暂不接入 `privacy-filter`。**

这个决定的含义是：

- `new-api` 当前不增加正文自动脱敏能力
- 保持现有请求处理链路不变
- 后续在明确业务需要时再重新评估和实施

## 3. 做出该决定的原因

### 3.1 不是当前功能阻塞项

不接入 `privacy-filter` 不会影响 `new-api` 的核心功能，包括：

- 请求转发
- 模型路由
- 计费
- 鉴权
- 常规 API 使用

### 3.2 接入存在额外复杂度

`new-api` 当前存在 `pass-through` 请求直传路径。  
如果只修改 DTO，不同步处理原始请求体，可能出现：

- 本地看起来已脱敏
- 实际上上游仍收到原文

这会造成“已经安全处理”的误判。

### 3.3 脱敏会影响部分 LLM 效果

`privacy-filter` 的方式是把原始值替换成固定占位符，例如：

- `[邮箱]`
- `[电话]`
- `[身份证]`
- `[银行卡]`
- `[IP]`
- `[密钥]`

这会对以下任务带来更明显影响：

- embeddings
- 日志/配置/代码排障
- 精确实体问答
- 依赖原始字符串的分析任务

### 3.4 当前阶段收益暂时未明显高于成本

如果当前还不是高风险公网、多租户、真实敏感数据密集场景，则可以先不引入这层复杂度。

## 4. 当前接受的风险

暂不接入意味着接受以下风险：

1. 用户正文中的敏感信息不会自动脱敏
   - 邮箱
   - 手机号
   - 身份证号
   - 银行卡号
   - API Key / Token / Secret / Private Key 等

2. 向第三方模型发送请求时，可能原样携带敏感内容

3. 在 `DEBUG=true` 的情况下，部分请求体可能出现在 debug 日志中

## 5. 当前已有能力的边界

当前 `new-api` 已有的是：

- 敏感词黑名单检查
- 部分字段级过滤（如部分安全/存储/标识字段）

当前 **没有** 的是：

- 正文级 PII 自动脱敏
- 正文级 secret 自动识别与替换
- 统一的出站文本清洗层

因此，现有机制不能替代 `privacy-filter` 这类正文脱敏能力。

## 6. 什么时候重新评估

当出现以下任一情况时，应重新评估接入：

- 对外开放给真实用户
- 进入多租户 / SaaS 场景
- 用户开始频繁上传或粘贴：
  - 日志
  - 配置文件
  - 源码
  - `.env`
  - 敏感业务文本
- 接入第三方模型的数据安全要求提高
- 需要补充合规/隐私保护说明
- 真实出现“敏感数据误发上游”的案例

## 7. 后续若要接入，推荐顺序

若后续决定实施，建议按以下顺序推进：

1. OpenAI Embeddings
2. Audio 文本字段
3. Gemini Embeddings
4. 再评估：
   - Chat / Claude / Gemini Chat
   - Responses
   - Image / Rerank
   - pass-through 兼容

## 8. 后续实施原则

后续如果重启此项工作，遵循以下原则：

### 原则 1：先做小闭环，不一次接全

先从低风险、文本边界清晰、不会被 pass-through 绕过的链路切入。

### 原则 2：不要半接入

如果未来覆盖聊天主链，必须明确处理 pass-through 原始 body 问题，避免产生安全错觉。

### 原则 3：安全收益与模型效果并行评估

不是所有业务都适合默认强制脱敏。应按场景区分启用策略。

## 9. 相关代码位置（评估依据）

### 统一请求入口
- `controller/relay.go`

### 当前敏感词检查
- `setting/sensitive.go`
- `service/sensitive.go`

### 请求体缓存与复用
- `common/gin.go`
- `common/body_storage.go`
- `middleware/body_cleanup.go`

### 受 pass-through 影响的主要 handler
- `relay/compatible_handler.go`
- `relay/claude_handler.go`
- `relay/gemini_handler.go`
- `relay/responses_handler.go`
- `relay/image_handler.go`
- `relay/rerank_handler.go`

### 非 pass-through、适合未来优先接入的链路
- `relay/embedding_handler.go`
- `relay/audio_handler.go`

## 10. 最终结论

**当前阶段，暂缓接入 `privacy-filter` 是合理选择。**

原因不是该项目没有价值，而是：

- 当前收益未必大于接入与维护成本
- 接入若处理不完整，存在错误安全感风险
- 脱敏会对部分 LLM 任务效果造成可感知影响

后续当业务进入更高隐私风险阶段时，再按小步、分阶段方式接入更合适。
