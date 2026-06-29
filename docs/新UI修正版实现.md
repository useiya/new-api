# 🔧 新 UI 修正版实现代码

> 基于实际项目结构  
> 使用 shadcn/ui + React Hook Form + TanStack Router

---

## 📁 项目结构说明

```
web/default/src/
├── routes/                         # TanStack Router 文件路由
│   └── _authenticated/
│       ├── channels/index.tsx      # 渠道列表页（路由定义）
│       ├── keys/index.tsx          # Token 列表页（路由定义）
│       └── system-settings/
│           └── operations/
│               ├── index.tsx       # 运营设置（重定向）
│               └── $section.tsx    # 运营设置子页面
└── features/                       # 功能模块
    ├── channels/
    │   ├── components/
    │   │   └── drawers/
    │   │       └── channel-mutate-drawer.tsx  # 渠道编辑抽屉
    │   └── types.ts                # Channel 类型定义
    ├── keys/
    │   └── components/
    │       └── ...                 # Token 相关组件
    └── system-settings/
        └── operations/
            └── section-registry.tsx  # 运营设置 section 注册
```

---

## 🎯 实施步骤

### Step 1：更新 Channel 类型定义（5 分钟）

**文件**：`web/default/src/features/channels/types.ts`

在 `channelSchema` 中添加字段：

```typescript
export const channelSchema = z.object({
  id: z.number(),
  type: z.number(),
  key: z.string(),
  // ... 现有字段 ...
  
  // ⭐ 新增：单渠道重试配置
  retry_times: z.number().default(5),
  retry_delay_ms: z.number().default(1000),
  
  // ... 其他字段 ...
})
```

---

### Step 2：更新渠道编辑表单（30 分钟）

**文件**：`web/default/src/features/channels/components/drawers/channel-mutate-drawer.tsx`

#### 2.1 更新表单 Schema

找到 `channelFormSchema` 定义（大约在 `lib/schema.ts` 或同文件中），添加字段：

```typescript
export const channelFormSchema = z.object({
  // ... 现有字段 ...
  
  // ⭐ 新增
  retry_times: z.number().min(1).max(10).default(5),
  retry_delay_ms: z.number().min(0).max(10000).default(1000),
})
```

#### 2.2 在渠道编辑抽屉中添加表单字段

在 `channel-mutate-drawer.tsx` 的表单中，找到合适的位置（建议在"高级设置"区域），添加：

```tsx
{/* ⭐ 新增：重试配置 Section */}
<div className={sideDrawerSectionClassName}>
  <h3 className="text-base font-semibold mb-4">重试配置</h3>
  
  {/* 单渠道重试次数 */}
  <FormField
    control={form.control}
    name="retry_times"
    render={({ field }) => (
      <FormItem>
        <FormLabel>单渠道重试次数</FormLabel>
        <FormControl>
          <Input
            type="number"
            min={1}
            max={10}
            {...field}
            onChange={(e) => field.onChange(parseInt(e.target.value))}
          />
        </FormControl>
        <FormDescription>
          该渠道失败后的重试次数（默认 5）
        </FormDescription>
        <FormMessage />
      </FormItem>
    )}
  />

  {/* 重试延迟 */}
  <FormField
    control={form.control}
    name="retry_delay_ms"
    render={({ field }) => (
      <FormItem>
        <FormLabel>重试延迟（毫秒）</FormLabel>
        <FormControl>
          <Input
            type="number"
            min={0}
            max={10000}
            step={100}
            {...field}
            onChange={(e) => field.onChange(parseInt(e.target.value))}
          />
        </FormControl>
        <FormDescription>
          每次重试之间的延迟（默认 1000ms）
        </FormDescription>
        <FormMessage />
      </FormItem>
    )}
  />
</div>
```

---

### Step 3：创建系统行为配置 Section（45 分钟）

**文件**：`web/default/src/features/system-settings/general/system-behavior-section.tsx`

找到现有的 `SystemBehaviorSection` 组件，添加新字段：

```tsx
import { useState } from 'react'
import { useForm } from 'react-hook-form'
import { zodResolver } from '@hookform/resolvers/zod'
import { z } from 'zod'
import { toast } from 'sonner'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { updateOption } from '../../api'

// 更新 Schema
const systemBehaviorSchema = z.object({
  RetryTimes: z.number().min(1).max(20).default(3),
  // ... 其他现有字段 ...
})

type SystemBehaviorFormValues = z.infer<typeof systemBehaviorSchema>

interface SystemBehaviorSectionProps {
  defaultValues: SystemBehaviorFormValues
}

export function SystemBehaviorSection({ defaultValues }: SystemBehaviorSectionProps) {
  const [isSaving, setIsSaving] = useState(false)

  const form = useForm<SystemBehaviorFormValues>({
    resolver: zodResolver(systemBehaviorSchema),
    defaultValues,
  })

  const onSubmit = async (data: SystemBehaviorFormValues) => {
    setIsSaving(true)
    try {
      await Promise.all([
        updateOption('RetryTimes', data.RetryTimes.toString()),
        // ... 其他字段的更新 ...
      ])
      toast.success('保存成功')
    } catch (error) {
      toast.error('保存失败')
    } finally {
      setIsSaving(false)
    }
  }

  return (
    <Form {...form}>
      <form onSubmit={form.handleSubmit(onSubmit)} className="space-y-6">
        {/* ⭐ 新增：渠道池重试配置 */}
        <FormField
          control={form.control}
          name="RetryTimes"
          render={({ field }) => (
            <FormItem>
              <FormLabel>渠道池重试次数（全局）</FormLabel>
              <FormControl>
                <Input
                  type="number"
                  min={1}
                  max={20}
                  {...field}
                  onChange={(e) => field.onChange(parseInt(e.target.value))}
                  className="w-32"
                />
              </FormControl>
              <FormDescription>
                最多尝试几个不同的渠道（默认 3）。所有 Token 的默认值，可在 Token 配置中覆盖
              </FormDescription>
            </FormItem>
          )}
        />

        {/* ... 其他现有字段 ... */}

        <Button type="submit" disabled={isSaving}>
          {isSaving ? '保存中...' : '保存'}
        </Button>
      </form>
    </Form>
  )
}
```

**更新 section-registry.tsx**：

确保 `RetryTimes` 传递给 SystemBehaviorSection：

```typescript
{
  id: 'behavior',
  titleKey: 'System Behavior',
  build: (settings: OperationsSettings) => (
    <SystemBehaviorSection
      defaultValues={{
        RetryTimes: settings.RetryTimes || 3,  // ⭐ 新增
        // ... 其他字段 ...
      }}
    />
  ),
},
```

---

### Step 4：更新 OperationsSettings 类型（5 分钟）

**文件**：`web/default/src/features/system-settings/types.ts`

在 `OperationsSettings` 类型中添加：

```typescript
export interface OperationsSettings {
  // ⭐ 新增
  RetryTimes?: number
  
  // ... 其他现有字段 ...
  ChannelDisableThreshold?: number
  QuotaRemindThreshold?: number
  // ...
}
```

---

### Step 5：更新 Token 类型定义（5 分钟）

**文件**：`web/default/src/features/keys/types.ts`（或相应文件）

在 Token schema 中添加字段：

```typescript
export const apiKeySchema = z.object({
  id: z.number(),
  key: z.string(),
  // ... 现有字段 ...
  
  // ⭐ 新增：渠道池重试（覆盖全局）
  max_channel_attempts: z.number().nullable().default(null),
  
  // ... 其他字段 ...
})

export type ApiKey = z.infer<typeof apiKeySchema>
```

---

### Step 6：更新 Token 编辑表单（30 分钟）

**文件**：查找 Token 编辑组件（可能在 `web/default/src/features/keys/components/` 下）

添加表单字段：

```tsx
{/* ⭐ 新增：高级配置 Section */}
<div className={sideDrawerSectionClassName}>
  <h3 className="text-base font-semibold mb-4">高级配置</h3>
  
  <FormField
    control={form.control}
    name="max_channel_attempts"
    render={({ field }) => (
      <FormItem>
        <FormLabel>渠道池重试次数（覆盖全局）</FormLabel>
        <FormControl>
          <Input
            type="number"
            min={1}
            max={20}
            placeholder="留空使用全局配置"
            {...field}
            value={field.value ?? ''}
            onChange={(e) => {
              const value = e.target.value
              field.onChange(value ? parseInt(value) : null)
            }}
          />
        </FormControl>
        <FormDescription>
          该 Token 最多尝试几个渠道，留空使用系统全局配置（默认 3）
        </FormDescription>
      </FormItem>
    )}
  />
</div>
```

---

## 🗄️ 数据库迁移

**SQL**（与之前相同）：

```sql
-- 渠道表
ALTER TABLE channels 
  ADD COLUMN retry_times INT DEFAULT 5,
  ADD COLUMN retry_delay_ms INT DEFAULT 1000;

-- Token 表
ALTER TABLE tokens 
  ADD COLUMN max_channel_attempts INT DEFAULT NULL;

-- 全局配置
INSERT INTO options (`key`, value) VALUES 
  ('RetryTimes', '3')
ON DUPLICATE KEY UPDATE value = '3';
```

---

## ✅ 验收测试

### 1. 编译测试
```bash
cd web/default
bun install
bun run build
```

### 2. 类型检查
```bash
bun run type-check
```

### 3. 功能测试

**渠道配置**：
1. 打开渠道管理
2. 点击编辑渠道
3. 在"重试配置" section 中修改值
4. 保存并验证

**系统设置**：
1. 打开系统设置 → 运营 → System Behavior
2. 修改"渠道池重试次数"
3. 保存并验证

**Token 配置**：
1. 打开 Token 管理
2. 点击编辑 Token
3. 在"高级配置" section 中设置值
4. 保存并验证

---

## 📝 关键点总结

### 使用的组件（shadcn/ui）
```tsx
import { Form, FormControl, FormDescription, FormField, FormItem, FormLabel } from '@/components/ui/form'
import { Input } from '@/components/ui/input'
import { Button } from '@/components/ui/button'
```

### 表单管理（React Hook Form）
```tsx
const form = useForm<FormValues>({
  resolver: zodResolver(schema),
  defaultValues,
})
```

### 路由（TanStack Router）
- 文件路由：`routes/_authenticated/channels/index.tsx`
- 功能模块：`features/channels/`

### 样式类
- `sideDrawerSectionClassName` - Section 容器
- `sideDrawerFormClassName` - 表单容器

---

## 🔧 故障排除

### 问题 1：找不到组件
**原因**：导入路径错误  
**解决**：使用 `@/components/ui/...` 导入

### 问题 2：类型错误
**原因**：Schema 未更新  
**解决**：确保 types.ts 中添加了新字段

### 问题 3：表单不显示
**原因**：未在正确的 drawer/dialog 中添加  
**解决**：在 `channel-mutate-drawer.tsx` 中搜索现有字段，在附近添加

---

**实施完成后，所有配置都可以在管理界面动态修改！** ✅
