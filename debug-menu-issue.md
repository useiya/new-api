# 非管理员看到管理员菜单 - 调试指南

## 问题描述
非管理员用户登录后看到了管理员菜单（渠道、模型、用户、兑换码、订阅管理、系统设置）。

## 已知信息

### 权限过滤逻辑位置
文件：`web/default/src/hooks/use-sidebar-view.ts`

```typescript
const rootNavGroups = useMemo<NavGroup[]>(() => {
  const isAdmin = userRole !== undefined && userRole >= ROLE.ADMIN
  return configFilteredRoot.filter((group) =>
    group.id === 'admin' ? isAdmin : true
  )
}, [configFilteredRoot, userRole])
```

### 角色定义
文件：`web/default/src/lib/roles.ts`

```typescript
export const ROLE = {
  GUEST: 0,
  USER: 1,
  ADMIN: 10,
  SUPER_ADMIN: 100,
}
```

## 调试步骤

### 1. 浏览器控制台检查

打开浏览器开发者工具（F12），在控制台执行：

```javascript
// 检查 localStorage 中的用户数据
const user = JSON.parse(localStorage.getItem('user') || 'null')
console.log('User data:', user)
console.log('User role:', user?.role)
console.log('Role type:', typeof user?.role)

// 检查权限判断
const ROLE_ADMIN = 10
console.log('Is admin?', user?.role >= ROLE_ADMIN)
```

### 2. 检查后端返回的用户数据

在浏览器开发者工具的 Network 标签中：
1. 刷新页面
2. 找到 `/api/user/self` 请求
3. 查看 Response，检查返回的 `role` 字段值

### 3. 可能的原因

#### 原因 1: role 字段类型错误
- **症状**: role 是字符串 `"1"` 而不是数字 `1`
- **结果**: `"1" >= 10` 在 JavaScript 中可能产生意外结果
- **修复**: 确保后端返回数字类型，或前端转换为数字

#### 原因 2: role 字段缺失
- **症状**: `user.role` 是 `undefined`
- **结果**: `undefined >= 10` 返回 `false`，但 `undefined !== undefined` 也是 `false`
- **修复**: 检查 `getSelf()` API 返回的数据

#### 原因 3: localStorage 数据污染
- **症状**: localStorage 中存储了旧的管理员数据
- **结果**: 用户重新登录后仍然使用旧数据
- **临时修复**: 清除浏览器 localStorage

### 4. 临时解决方案

如果是普通用户，可以手动隐藏管理员菜单：

```javascript
// 在浏览器控制台执行
localStorage.removeItem('user')
location.reload()
```

## 已添加调试日志

我已经在 `use-sidebar-view.ts` 中添加了调试日志。重新编译前端后，打开浏览器控制台会看到：

```
[useSidebarView] Debug: {
  userRole: <实际值>,
  'ROLE.ADMIN': 10,
  'userRole >= ROLE.ADMIN': <比较结果>,
  isAdmin: <是否管理员>,
  'typeof userRole': <类型>,
  'userRole === undefined': <是否undefined>
}
```

## 编译前端查看调试信息

```bash
cd /Users/libo/Work/projects/code/tools/new-api/web/default
bun install
bun run build
```

然后重启后端服务，登录后查看浏览器控制台的调试信息。

## 需要确认的信息

请提供以下信息以便进一步诊断：

1. 浏览器控制台中 `localStorage.getItem('user')` 的完整内容
2. Network 标签中 `/api/user/self` 返回的完整响应
3. 控制台中的 `[useSidebarView] Debug` 日志输出
4. 该用户在后端数据库中的实际 `role` 值（执行 SQL：`SELECT id, username, role FROM users WHERE username='<用户名>'`）
