# PackyAPI 风格新 UI 全站整改方案

> 生成时间：2026-06-25  
> 参考对象：`https://www.packyapi.com/`、`https://www.packyapi.com/console/*`  
> 目标项目：`web/default`

---

## 1. 任务边界

基于 deep-interview 结果，本次方案的边界如下：

- 覆盖范围：**所有页面**
  - 公开页
  - 认证页
  - 登录后控制台页
- 允许改动：**视觉、布局、交互层升级**
- 不允许改动：
  - 信息架构
  - 导航分组
  - 路由路径
  - 页面职责
  - 后端逻辑 / API 契约
  - 数据字段 / 权限规则 / 计费规则
  - 新增大功能
- 风格方向：**优先靠拢 PackyAPI 那种冷静、高密度、弱装饰、偏运营后台的控制台风格**

换句话说，这不是“产品重构”，而是一次**全站表面层整改**。

---

## 2. 参考站的核心设计结论

### 2.1 视觉气质

PackyAPI 的整体气质不是 marketing-first，而是明显的：

- 开发者基础设施产品
- 运营后台 / 控制台优先
- 高信任感、低噪音
- 强调稳定、密度、效率，而不是炫技

它的优点不在“新奇”，而在**克制**：

- 大面积白底
- 深灰正文
- 单一主色蓝
- 细边框替代重阴影
- 圆角统一但不过分夸张
- 强信息块与弱装饰块区分明确

### 2.2 样式语言

从实际页面抓到的共性：

- 字体：`CustomFont, "PingFang SC", "Microsoft YaHei", "Helvetica Neue", Arial, Helvetica, sans-serif`
- 正文主色：`rgb(28, 31, 35)`
- 页面背景：`rgb(255, 255, 255)`
- 主要强调色：`rgb(0, 100, 250)`
- 统计卡 / 表格卡 / 表单卡圆角：约 `12px ~ 16px`
- 卡片边框：常见为 `1px solid rgba(28,31,35,0.08)`
- 顶栏高度：约 `64px`
- 侧栏宽度：约 `180px`
- 主内容区内边距：约 `24px`

### 2.3 信息密度策略

PackyAPI 做得最好的不是“更漂亮”，而是**单位屏幕的信息产出更高**：

- 顶部动作收敛为小型图标/胶囊按钮
- 左侧导航窄而稳定，不抢内容区
- 标题区高度较低，不做大 Hero
- 列表页把“筛选、批量操作、表头、空态”压在同一视区
- 表单页用连续分段步骤，但每段都很短
- 统计页先给关键数字，再给图表

这套密度模型比当前 `web/default` 更适合控制台。

### 2.4 交互语言

PackyAPI 的交互有几个稳定特征：

- 小按钮优先，且大量使用“弱操作按钮”
- 分段切换常用胶囊 segmented/pill 样式
- 空态很轻，不做过度插画和说明
- 表格支持“紧凑列表”“列设置”“导出 CSV”等工具性动作
- 金额、额度、次数都做成强 tabular 视觉
- 风险操作不靠强视觉冲击，而是靠布局位置和边框语义

---

## 3. PackyAPI 逐页分析

以下为已分析的参考页：

- `/`
- `/pricing`
- `/about`
- `/console`
- `/console/token`
- `/console/usage-detail`
- `/console/consumption-log`
- `/console/other-log`
- `/console/topup`
- `/console/invitation`
- `/console/billing`
- `/console/withdrawal`
- `/console/invoice`
- `/console/personal`

---

## 4. 控制台逐页拆解

### 4.1 `/console` 数据看板

#### 参考页特征

- 左窄侧栏 + 顶栏 + 主内容三段式非常稳定
- 页面标题区只有一句问候 + 时间范围切换
- 第一屏优先展示 4 组关键统计卡：
  - 账户数据
  - 使用统计
  - 资源消耗
  - 性能指标
- 图表区用单个大卡承载，不碎片化
- 右侧补充卡只承载 API Endpoint 这类高价值辅助信息
- 系统公告不抢首屏主要注意力

#### 对 `web/default` 的整改要求

- `dashboard` 首页不要继续偏“展示型仪表盘”，要改成**运营控制台首屏**
- 顶部只保留：
  - 标题
  - 时间范围切换
  - 极少量筛选
- 关键指标卡要从“松散多样式卡片”改为**统一规格的小型数据卡**
- 图表区域要减少装饰与间距，提升首屏数据密度
- 次要信息（API 入口、公告、说明）要降级到侧列或次屏

#### 本地对应

- 路由：
  - `web/default/src/routes/_authenticated/dashboard/index.tsx`
  - `web/default/src/routes/_authenticated/dashboard/$section.tsx`
- 模块：
  - `web/default/src/features/dashboard/index.tsx`
  - `web/default/src/features/dashboard/components/overview/*`
  - `web/default/src/features/dashboard/components/models/*`

---

### 4.2 `/console/token` 令牌管理

#### 参考页特征

- 页面进入即是工作区，不先讲概念
- 标题、创建引导、批量操作、搜索条在同一层
- 表格区是唯一主舞台
- 表头和工具条高度低，适合高频操作
- 空态非常轻，只提示“搜索无结果”

#### 对 `web/default` 的整改要求

- API Key 页面要从“通用后台表格”进一步收敛成**密集操作台**
- 筛选、批量操作、创建按钮、搜索输入框要压缩到一条主工具带
- 行高、表头、单元格内边距要更紧
- 状态 badge、额度、分组、密钥展示要更接近运营面板，而不是卡片化内容流
- 空态弱化，减少说明字数

#### 本地对应

- 路由：`web/default/src/routes/_authenticated/keys/index.tsx`
- 模块：
  - `web/default/src/features/keys/index.tsx`
  - `web/default/src/features/keys/components/api-keys-table.tsx`
  - `web/default/src/features/keys/components/api-keys-primary-buttons.tsx`
  - `web/default/src/features/keys/components/api-keys-mutate-drawer.tsx`

---

### 4.3 `/console/usage-detail`

#### 参考页特征

- 本质上是轻量明细页
- UI 结构非常朴素：筛选条 + 表格
- 不做额外装饰分组

#### 对 `web/default` 的整改要求

- 用量类页面不要套太多外框卡片
- 把“日志页”和“明细页”的视觉语言统一：
  - 同一套筛选条
  - 同一套表格密度
  - 同一套空态

#### 本地对应

- 路由：`web/default/src/routes/_authenticated/usage-logs/$section.tsx`
- 模块：
  - `web/default/src/features/usage-logs/index.tsx`
  - `web/default/src/features/usage-logs/components/usage-logs-table.tsx`

---

### 4.4 `/console/consumption-log`

#### 参考页特征

- 页首直接显示核心摘要：消耗额度、RPM、TPM
- 紧接着就是日志工具条：
  - 紧凑列表
  - 查询
  - 重置
  - 列设置
  - 导出 CSV
- 这是典型“运营日志台”

#### 对 `web/default` 的整改要求

- 日志页顶部要明确区分：
  - 快速指标
  - 操作工具条
  - 表格主体
- 工具条按钮应改为更轻、更扁的 pill/outline 风格
- 日志类页面要统一支持“紧凑密度”语义
- 表头视觉权重应低于数据本身

#### 本地对应

- 路由：`web/default/src/routes/_authenticated/usage-logs/$section.tsx`
- 模块：
  - `web/default/src/features/usage-logs/index.tsx`
  - `web/default/src/features/usage-logs/components/usage-logs-table.tsx`

---

### 4.5 `/console/other-log`

#### 参考页特征

- 极简日志页
- 只有类型过滤、时间、详情
- 页面价值在“快速扫读”，而不是“视觉丰富”

#### 对 `web/default` 的整改要求

- 对低复杂度日志页，去掉无意义的额外结构层
- 重点提升：
  - 文本对齐
  - 列宽优先级
  - 行级信息扫描效率

#### 本地对应

- 同 `usage-logs` 模块

---

### 4.6 `/console/topup` 钱包管理

#### 参考页特征

- 页面是分段式支付表单
- 用 `01 / 02 / 03` 的步骤结构把复杂支付流程切开
- 顶部允许有一次“强视觉”品牌带，但内容区仍保持理性排版
- 支付金额、支付方式、票据说明分区清晰

#### 对 `web/default` 的整改要求

- 钱包页要从“功能卡片拼接”改为**付款流程页面**
- 充值金额、支付方式、账单信息、充值记录要按流程顺序展开
- 当前 `RechargeFormCard` 可以保留功能，但视觉上要：
  - 减少卡片数量
  - 降低 hover 设计存在感
  - 统一输入框与金额块的尺寸语言
- 钱包页允许保留一个强视觉头部，但只限于顶部摘要区

#### 本地对应

- 路由：`web/default/src/routes/_authenticated/wallet/index.tsx`
- 模块：
  - `web/default/src/features/wallet/index.tsx`
  - `web/default/src/features/wallet/components/recharge-form-card.tsx`
  - `web/default/src/features/wallet/components/wallet-stats-card.tsx`
  - `web/default/src/features/wallet/components/dialogs/*`

---

### 4.7 `/console/invitation`

#### 参考页特征

- 先摘要，再链接，再记录，再规则说明
- 返佣/奖励页面本质是“财务运营工具”，不是营销页
- 说明文案虽然多，但结构分层清楚

#### 对 `web/default` 的整改要求

- 邀请、返佣、兑换码、订阅相关页面都要减少“营销氛围”
- 先给收益事实，再给动作按钮，再给规则说明
- 规则说明区要弱化视觉，但增强层级与可扫读性

#### 本地对应

- 直接对应：
  - `web/default/src/features/wallet/components/affiliate-rewards-card.tsx`
- 近似继承：
  - `web/default/src/routes/_authenticated/subscriptions/index.tsx`
  - `web/default/src/routes/_authenticated/redemption-codes/index.tsx`

---

### 4.8 `/console/billing`

#### 参考页特征

- 财务记录页就是纯表格工作区
- 没有额外解释和大面积装饰

#### 对 `web/default` 的整改要求

- 账单、订单、订阅购买记录等页面都应采用“财务工作台”样式：
  - 低彩度
  - 高对齐
  - 数字优先
  - 弱空态

#### 本地对应

- 直接对应：
  - `web/default/src/features/wallet/components/dialogs/billing-history-dialog.tsx`
- 近似继承：
  - `web/default/src/features/subscriptions/*`

---

### 4.9 `/console/withdrawal`

#### 参考页特征

- 结构仍然是筛选 + 表格
- 动作入口不多，页面非常收敛

#### 对 `web/default` 的整改要求

- 凡是“申请/审批/记录”类页面都要收敛为这种工具页
- 不需要额外 banner、说明盒、渐变背景

#### 本地对应

- `wallet` 相关提现能力
- 后续可扩展到任何资金申请页、记录页

---

### 4.10 `/console/invoice`

#### 参考页特征

- 发票页是典型 B2B 运营页
- 表格字段非常事务化，没有视觉噱头

#### 对 `web/default` 的整改要求

- 发票/票据/企业资料相关页必须偏“商用后台”，不应沿用偏消费型 UI
- 表格和表单文本样式要更严肃

#### 本地对应

- 直接对应：`wallet` / `billing` 相关子功能

---

### 4.11 `/console/personal`

#### 参考页特征

- 个人中心采用：
  - 顶部资料摘要
  - 安全 / 绑定 / 隐私 / 兑换 / 通知 等连续模块
- 允许一个顶部品牌头图，但下方模块非常克制
- 开关、按钮、绑定状态全部偏运营设置风格

#### 对 `web/default` 的整改要求

- 当前 `Profile` 页需要从“多卡片陈列”收敛为**连续设置工作区**
- `ProfileHeader` 保留摘要，但下方卡片减少视觉分裂感
- 安全、Passkey、2FA、隐私、通知等模块要形成一套统一设置样式
- “设置卡”不应每块都像独立营销卡片

#### 本地对应

- 路由：`web/default/src/routes/_authenticated/profile/index.tsx`
- 模块：
  - `web/default/src/features/profile/index.tsx`
  - `web/default/src/features/profile/components/profile-header.tsx`
  - `web/default/src/features/profile/components/profile-settings-card.tsx`
  - `web/default/src/features/profile/components/profile-security-card.tsx`
  - `web/default/src/features/profile/components/passkey-card.tsx`
  - `web/default/src/features/profile/components/two-fa-card.tsx`

---

## 5. 公开页与认证页整改方向

虽然 PackyAPI 的最佳体验主要体现在控制台，但其首页和公共顶栏也提供了明确方向。

### 5.1 公开页

#### 参考方向

- 顶栏克制，动作明确
- 首页 Hero 不是营销大片，而是产品价值摘要
- 功能说明与工作流步骤简洁直接
- 语言偏“企业 AI 基础设施”，而不是炫目的创业官网

#### 对 `web/default` 的整改要求

- 首页去掉过重的渐变、发光、展示型组件
- Hero 改成：
  - 明确价值主张
  - 低噪音 CTA
  - 更接近开发者平台首页
- Features / How It Works / CTA 统一成理性 SaaS 结构
- Footer 与 Header 向控制台品牌语言靠拢

#### 本地对应

- `web/default/src/routes/index.tsx`
- `web/default/src/features/home/*`
- `web/default/src/components/layout/components/public-header.tsx`
- `web/default/src/components/layout/components/footer.tsx`

### 5.2 认证页

#### 参考方向

- 登录注册页应当是“进入控制台前的一致过渡层”
- 气质上应该介于公开页与控制台之间

#### 对 `web/default` 的整改要求

- `AuthLayout` 改成更静态、更品牌化的登录壳层
- 表单视觉需要更接近控制台表单：
  - 更明确的字段节奏
  - 更轻的辅助文案
  - 更强的提交主按钮
- 第三方登录 / Passkey / WeChat 登录区块需要被收进统一表单层级

#### 本地对应

- `web/default/src/features/auth/auth-layout.tsx`
- `web/default/src/features/auth/sign-in/*`
- `web/default/src/features/auth/sign-up/*`
- `web/default/src/routes/(auth)/*`

---

## 6. 设计系统级整改原则

这部分适用于所有页面。

### 6.1 顶栏

目标：向 PackyAPI 顶栏靠拢。

要求：

- 高度收敛到稳定单行
- 图标按钮统一尺寸
- 右侧用户信息、语言、通知、文档入口都用小型胶囊/图标按钮
- 降低多余阴影和玻璃效果

本地触点：

- `web/default/src/components/layout/components/public-header.tsx`
- `web/default/src/components/layout/components/app-header.tsx`
- `web/default/src/components/layout/components/header.tsx`

### 6.2 侧栏

目标：向 PackyAPI 左窄侧栏靠拢。

要求：

- 降低装饰性
- 活跃态使用浅蓝底，而不是重色块
- 分组标题更轻
- 一级导航图标统一线性化
- 确保控制台页面的内容区优先级高于侧栏

本地触点：

- `web/default/src/components/layout/components/app-sidebar.tsx`
- `web/default/src/components/layout/lib/sidebar-view-registry.ts`

### 6.3 页面标题区

目标：把 `SectionPageLayout` 从“页面头”改成“工作区头”。

要求：

- 标题缩短高度
- Actions 更像工具带
- Breadcrumb、Tabs、Filters 层级更清楚

本地触点：

- `web/default/src/components/layout/components/section-page-layout.tsx`

### 6.4 卡片

目标：保留卡片，但改成控制台卡片。

要求：

- 统一圆角 `12px ~ 16px`
- 弱阴影，强边框
- 减少每张卡自己的个性化装饰
- 避免一个页面出现过多不同风格的卡片

### 6.5 表格

目标：所有表格向 PackyAPI 的“密集操作台”靠拢。

要求：

- 减少表格头部高度
- 搜索与筛选区压缩
- 空态弱化
- 行级操作尽量保持单行
- 数字列使用 tabular 风格

### 6.6 表单

目标：从“组件展示式表单”改成“任务完成式表单”。

要求：

- 大流程用步骤分段
- 小设置用连续设置列表
- 标签、描述、输入框之间的间距缩短
- 开关与状态文本组合要更像系统设置

---

## 7. `web/default` 路由与参考页映射

| 页面族 | 本地路由 / 模块 | 参考页 | 整改重点 |
| --- | --- | --- | --- |
| 首页 | `routes/index.tsx` / `features/home/*` | `/` | 去营销化，改成开发者基础设施首页 |
| 模型广场 / 定价 | `routes/pricing/*` / `features/pricing/*` | `/pricing` | 筛选栏与列表工作区收敛 |
| 关于 / 法务 | `routes/about/*`、`privacy-policy.tsx`、`user-agreement.tsx` | `/about` | 弱装饰、强文本层级 |
| 登录注册 | `features/auth/*` | 控制台顶栏 + 首页公共层 | 成为进入控制台前的一致过渡层 |
| 仪表盘 | `routes/_authenticated/dashboard/*` | `/console` | 运营型首屏、指标先行 |
| API Keys | `routes/_authenticated/keys/` | `/console/token` | 紧凑操作台 |
| 日志 / 明细 | `routes/_authenticated/usage-logs/*` | `/console/usage-detail` `/console/consumption-log` `/console/other-log` | 统一筛选条、密集表格 |
| 钱包 / 充值 | `routes/_authenticated/wallet/` | `/console/topup` | 流程式支付工作区 |
| 个人中心 | `routes/_authenticated/profile/` | `/console/personal` | 连续设置工作区 |
| 订阅 / 返佣 / 兑换码 | `features/subscriptions/*`、`redemption-codes/*`、`wallet affiliate` | `/console/invitation` `/console/billing` | 财务运营面板化 |
| 渠道 / 模型 / 用户 | `routes/_authenticated/channels/*`、`models/*`、`users/*` | `/console/token` + `/console` + `/console/personal` | 表格密度 + 设置连贯性 |
| 系统设置 | `routes/_authenticated/system-settings/*` | `/console/personal` | 设置页统一成连续配置面板 |
| Playground / Chat | `routes/_authenticated/playground/*`、`chat/*` | `/console` 的运营壳层 | 保持低装饰工作区，减少秀场感 |
| 错误页 / setup | `(errors)/*`、`setup/*` | 公开页低噪音语言 | 简洁、直接、品牌一致 |

---

## 8. 分阶段落地顺序

这里的阶段不是信息架构重组，而是**在现有结构上逐批替换表面层**。

### Phase 1：先统一壳层与基础工作区

目标：先解决“看起来不像一个系统”的问题。

范围：

- `PublicHeader`
- `AppHeader`
- `AppSidebar`
- `SectionPageLayout`
- 全局卡片 / 按钮 / 输入框 / 表格密度 token
- `theme.css`、`index.css` 中与视觉节奏直接相关的部分

验收标准：

- 公开页与控制台明显属于同一品牌系统
- 控制台页密度显著提高
- 顶栏 / 侧栏 / 标题区样式统一

### Phase 2：优先改高频控制台页

范围：

- Dashboard
- API Keys
- Usage Logs
- Wallet
- Profile

原因：

- 与 PackyAPI 参考页最接近
- 这是用户最频繁操作的核心表面

验收标准：

- 列表页和日志页具备明显的“运营控制台”气质
- 钱包和个人页从“多卡片展示”转为“任务流 / 设置流”

### Phase 3：补齐公开页与认证页

范围：

- Home
- Pricing
- About
- Sign In
- Sign Up
- Forgot / Reset / OTP / OAuth

验收标准：

- 公开页不再与控制台风格断裂
- 登录注册成为统一入口层，而不是另一套产品

### Phase 4：扩展到所有后台次级页面

范围：

- Channels
- Models
- Users
- Subscriptions
- Redemption Codes
- System Settings
- Playground / Chat

验收标准：

- 所有后台页面使用同一套密度、卡片、表格、表单规范
- 不再出现某些页面“像控制台”，某些页面“像营销后台”的割裂感

---

## 9. 实施蓝图

### 9.1 先改基础组件，不先散点修页

优先改：

- `public-header.tsx`
- `app-header.tsx`
- `app-sidebar.tsx`
- `section-page-layout.tsx`
- 共享 Button / Input / Card / Table density

原因：

- 这些文件一旦定下来，后面的页面整改成本显著下降

### 9.2 页面整改优先顺序

1. `dashboard`
2. `keys`
3. `usage-logs`
4. `wallet`
5. `profile`
6. `home`
7. `auth`
8. `pricing/about/legal`
9. 其余后台页

### 9.3 每类页面的落地模板

#### 数据页模板

适用：

- Dashboard
- Models
- Rankings

做法：

- 小标题区
- 紧凑时间/筛选切换
- 指标卡一排
- 图表主卡一到两块
- 次要数据不抢首屏

#### 列表页模板

适用：

- Keys
- Usage Logs
- Channels
- Users
- Billing / Invoice / Withdrawal

做法：

- 标题 + 主工具带
- 表格主舞台
- 极轻空态
- 批量操作与筛选压缩

#### 表单页模板

适用：

- Wallet
- Profile
- System Settings

做法：

- 分段式连续区块
- 少卡片、多节段
- 强调填写流程和状态，而不是组件展示

---

## 10. 本次整改的判断标准

如果整改完成后，页面呈现出以下状态，说明方向正确：

- 首屏更安静，但信息更多
- 装饰减少，但操作效率更高
- 表格、日志、设置页比现在更像真实运营后台
- 首页与登录页不再像另一套产品
- 所有页面看起来属于同一家公司、同一系统

如果整改后仍然出现以下现象，说明方向偏了：

- 渐变和发光仍然过多
- 控制台页仍然像营销页
- 卡片种类太多、每页视觉语言不一致
- 表格页顶部空间浪费严重
- 设置页仍然是“很多小卡片拼在一起”

---

## 11. 结论

PackyAPI 值得借鉴的不是某个单独组件，而是一整套一致的方法：

- 公开页克制
- 登录页过渡自然
- 控制台高密度
- 财务页偏事务化
- 设置页偏连续配置面板
- 全站只用很少的视觉语汇

对 `web/default` 来说，最关键的不是继续“做新”，而是**把整个新 UI 收敛成一个可信的开发者控制台系统**。

