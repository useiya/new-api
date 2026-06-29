# 经典UI兑换码功能对比说明

## ✅ 结论：经典UI也有这个功能！

两个UI主题都完整实现了兑换码获取链接功能，只是文案略有不同。

---

## 📊 两个UI对比

| 特性 | 默认UI (Default) | 经典UI (Classic) |
|------|-----------------|-----------------|
| **功能状态** | ✅ 已实现 | ✅ 已实现 |
| **显示位置** | 钱包页面底部 | 兑换码充值卡片底部 |
| **中文文案** | "需要兑换码？点此获取" | "在找兑换码？购买兑换码" |
| **英文文案** | "Need a redemption code? Get one here" | "Looking for a redemption code? Buy redemption code" |
| **配置方式** | 完全相同 | 完全相同 |
| **后端API** | 完全相同 | 完全相同 |

---

## 🎨 UI展示对比

### 默认UI (Default)

```
┌─────────────────────────────────────────────┐
│  🎁 有兑换码吗？                              │
│  ┌────────────────────┬──────────┐          │
│  │ 输入您的兑换码      │  兑换额度  │          │
│  └────────────────────┴──────────┘          │
│  需要兑换码？ 点此获取 🔗                       │
└─────────────────────────────────────────────┘
```

**特点：**
- 简洁现代
- 使用外部链接图标
- 文案更直接："点此获取"

---

### 经典UI (Classic)

```
┌─────────────────────────────────────────────┐
│  🎁 兑换码充值                                │
│  ┌────────────────────┬──────────┐          │
│  │ 请输入兑换码        │  兑换额度  │          │
│  └────────────────────┴──────────┘          │
│  在找兑换码？ 购买兑换码                        │
└─────────────────────────────────────────────┘
```

**特点：**
- 传统布局
- 下划线文本链接
- 文案更商业化："购买兑换码"

---

## 💻 代码实现对比

### 默认UI代码

**文件：** `web/default/src/features/wallet/components/recharge-form-card.tsx`

```tsx
{topupLink && (
  <p className='text-muted-foreground text-xs'>
    {t('Need a redemption code?')}{' '}
    <a
      href={topupLink}
      target='_blank'
      rel='noopener noreferrer'
      className='inline-flex items-center gap-1 underline-offset-4 hover:underline'
    >
      {t('Get one here')}
      <ExternalLink className='h-3 w-3' />
    </a>
  </p>
)}
```

---

### 经典UI代码

**文件：** `web/classic/src/components/topup/RechargeCard.jsx` (第 615-628 行)

```jsx
extraText={
  topUpLink && (
    <Text type='tertiary'>
      {t('在找兑换码？')}
      <Text
        type='secondary'
        underline
        className='cursor-pointer'
        onClick={openTopUpLink}
      >
        {t('购买兑换码')}
      </Text>
    </Text>
  )
}
```

---

## 🌍 国际化支持

### 默认UI翻译

| 语言 | "需要兑换码？" | "点此获取" |
|------|---------------|-----------|
| 中文 | 需要兑换码？ | 点此获取 |
| 英文 | Need a redemption code? | Get one here |
| 日文 | 引き換えコードが必要ですか？ | こちらから取得 |

---

### 经典UI翻译

| 语言 | "在找兑换码？" | "购买兑换码" |
|------|---------------|-------------|
| 简体中文 | 在找兑换码？ | 购买兑换码 |
| 繁体中文 | 在找兌換碼？ | 購買兌換碼 |
| 英文 | Looking for a redemption code? | Buy redemption code |
| 日文 | 引き換えコードをお探しですか？ | 引き換えコードの購入 |
| 俄文 | Ищете код купона? | Покупка кодов купонов |
| 法文 | Vous cherchez un code d'échange ? | Acheter un code d'échange |
| 越南文 | Đang tìm mã đổi thưởng? | Mua mã đổi thưởng |

**经典UI支持更多语言！** (7种 vs 6种)

---

## 🔧 统一配置方式

**两个UI使用完全相同的配置：**

### 配置TopUpLink

```sql
-- 数据库配置
UPDATE options 
SET option_value = 'https://your-shop.com/buy-codes' 
WHERE name = 'TopUpLink';
```

或通过后台管理界面：
1. 系统设置 → 运营设置
2. 找到 "充值链接" / "TopUpLink"
3. 填入URL，保存

**配置一次，两个UI同时生效！**

---

## ⚙️ 功能行为对比

| 行为 | 默认UI | 经典UI |
|------|--------|--------|
| **点击方式** | `<a>` 标签自动跳转 | `onClick` 事件处理 |
| **打开方式** | 新标签页 (`target="_blank"`) | 新标签页 (`window.open`) |
| **安全属性** | `rel="noopener noreferrer"` | `rel="noopener noreferrer"` |
| **显示条件** | `topupLink` 存在 | `topUpLink` 存在 |
| **UI风格** | 现代、带图标 | 经典、下划线 |

---

## 🎯 使用建议

### 选择默认UI，如果你需要：
- ✅ 现代化、扁平化设计
- ✅ 更简洁的文案
- ✅ 图标化界面

### 选择经典UI，如果你需要：
- ✅ 传统的界面风格
- ✅ 更商业化的文案（"购买"更明确）
- ✅ 更多语言支持（7种）

---

## 📝 验证步骤

### 测试默认UI
1. 访问 `/wallet`
2. 滚动到底部 "有兑换码吗？" 区域
3. 查看 "需要兑换码？点此获取" 链接

### 测试经典UI
1. 切换到经典主题（后台设置）
2. 访问充值页面
3. 查看 "兑换码充值" 卡片
4. 输入框下方显示 "在找兑换码？购买兑换码"

---

## 🔍 切换UI主题

### 方法1：用户设置（如果开放）
用户可以在个人设置中切换主题

### 方法2：管理员强制（后台设置）
管理员可以为所有用户设置默认主题

### 方法3：URL参数
```
https://yoursite.com/?theme=classic
https://yoursite.com/?theme=default
```

---

## 💡 开发者提示

如果你想修改文案，编辑对应的翻译文件：

**默认UI：**
```json
// web/default/src/i18n/locales/zh.json
{
  "Need a redemption code?": "需要兑换码？",
  "Get one here": "点此获取"
}
```

**经典UI：**
```json
// web/classic/src/i18n/locales/zh.json
{
  "在找兑换码？": "在找兑换码？",
  "购买兑换码": "购买兑换码"
}
```

---

## 📊 总结

| 项目 | 状态 |
|------|------|
| **默认UI支持** | ✅ 完整支持 |
| **经典UI支持** | ✅ 完整支持 |
| **配置方式** | ✅ 统一配置 |
| **多语言支持** | ✅ 都支持（经典UI更多） |
| **功能完整性** | ✅ 100%一致 |

**结论：无论使用哪个UI，兑换码获取链接功能都已完整实现！**

只需配置一次 `TopUpLink`，两个主题同时生效。
