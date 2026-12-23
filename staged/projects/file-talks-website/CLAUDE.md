# CLAUDE.md

本文件为 Claude Code (claude.ai/code) 提供此仓库的开发指南。

## 基本规则

- 总是用中文进行回复，保持专业且明确。必要时补充英文术语；说明需聚焦用户价值与性能影响。
- 任何新增文案必须同步 `en/zh` 双语翻译，遵循 i18next 键名约定并通过 `npm run lint` 校验。
- 禁止引入未审查的后端逻辑或泄露密钥；所有配置使用 `import.meta.env` 管理。
- 尽量避免编写兼容性补丁或历史平台分支。
- 变更讨论以用户价值和系统稳定性为核心，不扩散无关信息。
- 不要防御性编程。

## 项目概述

File Talks 是一个基于 React 的 Web 应用，用户可以上传文档并与 AI 进行对话交流。支持访客模式（设备令牌）和注册用户模式，包含配额管理、WebSocket 实时通信和文档集合持久化功能。

## 核心原则

- **沉浸式体验与可及性**: 移动优先、WCAG 2.1 AA、Framer Motion 动画 ≤300 ms
- **边缘性能**: 首屏压缩 JS ≤200 KB，超出 50 KB 功能需懒加载并配合资源预抓和 Web Vitals 上报
- **静态优先**: Vite 产出静态构建，通过 HTTPS API 交互，并提供离线排队与状态提示
- **类型安全**: TypeScript `strict`、函数式组件、Zustand 与 TanStack Query 分别负责客户端与服务端状态
- **契约驱动异步**: 使用 `useMutation` 管理上传、轮询/流式获取处理状态，Zod 定义 API 模型且记录诊断信息

## 开发命令

- `npm run dev` - 启动开发服务器（端口 3000）
- `npm run build` - 构建生产版本
- `npm run preview` - 预览生产构建
- `npm run lint` - TypeScript 类型检查

**环境配置**: API 地址通过 `VITE_API_BASE_URL` 环境变量配置，参见 `.env.local`

## 核心架构

### 状态管理（Zustand）

1. **`sessionStore`** - 管理认证令牌、用户信息、配额和当前会话
2. **`authStore`** - 管理认证状态和登录表单
3. **`chatHistoryStore`** - 存储每个会话的聊天历史

### WebSocket 实时通信

- 位置: `src/shared/api/sessionSocket.ts`
- 事件: `upload-progress`, `assistant-message`, `session-ready`, `error`
- 生命周期: 当 `activeSession.sessionId` 变化时自动连接/重连

### API 客户端

- 统一入口: `src/shared/api/fileTalksApi.ts`
- Schema 验证: 使用 Zod 验证所有 API 响应 (`schemas.ts`)
- 路径别名: `@/*` 映射到 `./src/*`

### 目录结构

- **`src/features/auth/`** - 认证相关（登录、注册、兑换码）
- **`src/features/chat/`** - 聊天界面 (`ChatConsole`)
- **`src/features/upload/`** - 文件上传界面 (`UploadDeck`)
- **`src/features/session/`** - 主工作区协调器 (`SessionWorkspace`)
- **`src/features/history/`** - 文档集合侧边栏 (`HistorySidebar`)
- **`src/shared/`** - 共享组件、API、状态管理、工具函数

### 会话生命周期

1. **获取令牌**: 首次访问自动请求设备令牌
2. **启动会话**: 上传文件 → `startSession()` → 存储到 `sessionStore.activeSession`
3. **WebSocket**: 连接 socket → 收到 `session-ready` 事件 → 解锁聊天输入
4. **聊天循环**: 发送消息 → `sendChatMessage()` → WebSocket 返回 `assistant-message`
5. **结束会话**: 调用 `endSessionApi()` → 重置状态

### 工作流状态

`SessionWorkspace` 管理 5 个状态：
- **initializing** - 初始化中
- **welcome** - 欢迎页（显示上传界面）
- **uploading** - 文件处理中（显示进度）
- **chatting** - 聊天中
- **error** - 错误状态（显示重试按钮）

### 共享会话链接

应用支持通过 URL 参数共享会话：

- **格式**: `?session={sessionId}&collection={encodedHint}`
- **Collection Hint**: Base64 编码的 `{collectionId}:{sessionId}` (用于恢复持久化的文档集合)
- **启动逻辑**: 组件挂载时检查 URL 参数 → 如果存在 `?session=` 且无活动会话 → 尝试恢复集合或设置占位会话

### 样式系统

- **Tailwind CSS** 自定义主题扩展在 `tailwind.config.ts`
- **自定义颜色**: AI 主题调色板 (`ai-surface`, `ai-primary`, `ai-text-primary` 等)
- **玻璃拟态**: `.glass-panel` 类提供模糊效果和发光边框
- **深色主题**: 应用默认使用深色背景 (`bg-gem-onyx`)

### 国际化

- 框架: `react-i18next`
- 支持语言: 英语 (`en`)、中文 (`zh`)
- 翻译文件: `public/locales/{lang}/translation.json`

## 编码与命名规范

- **组件**: PascalCase (如 `ChatConsole`, `UploadDeck`)
- **Hooks & Store**: camelCase (如 `useLocalStorage`, `sessionStore`)
- **局部变量**: camelCase
- **生成资源与 Tailwind 图层**: kebab-case
- **样式方案**: Tailwind + `clsx` 是默认方案；如需自定义 CSS，必须放置在 `src/shared/` 并说明理由
- **状态流**: 保持显式状态流；外部请求失败时明确处理，所有异步分支提供用户友好的重试路径

## 核心实现模式

### Zod 类型安全

所有 API 响应都通过 Zod schema 验证后再映射到内部类型。添加新 API 接口时：
1. 在 `src/shared/api/schemas.ts` 定义 Zod schema
2. 在 `fileTalksApi.ts` 创建映射函数，将后端数据结构转换为前端类型
3. 导出类型化的 API 函数

### 配额管理

配额在两个层级追踪：
- **设备令牌**: 有限的请求次数，通过 `tokenStatusSchema` 追踪
- **用户账户**: 基于积分的余额系统，通过 `accountResponseSchema` 追踪

显示逻辑：访客模式在头部显示 `!isAuthenticated && quota?.remaining`，登录用户在个人资料下拉菜单显示。

### 文档集合持久化

当认证用户上传文件时：
- **自动持久化**: `buildAutoPersistPreference()` 自动使用文档名创建新集合
- **恢复会话**: 可通过 `resumeCollectionSession(collectionId)` 恢复集合
- **限制**: 当前后端不支持创建/更新/删除操作（参见 `fileTalksApi.ts` 中的存根函数）

### 错误处理

两种错误显示模式：
- **内联错误** (`inlineErrorKey`): 非阻塞错误，在当前 UI 中显示（如令牌请求失败）
- **致命错误** (`fatalErrorKey`): 全屏错误状态，显示重试/刷新按钮

错误键通过 i18n 文件中的 `errors.*` 命名空间翻译。

### TTL 存储

自定义存储适配器 (`src/shared/storage/createTTLJSONStorage.ts`) 封装了 localStorage 并支持自动过期。用于认证和聊天历史的持久化。

## 常见开发场景

### 添加新翻译

1. 在 `public/locales/en/translation.json` 添加键值
2. 在 `public/locales/zh/translation.json` 添加对应翻译
3. 组件中使用: `const { t } = useTranslation(); t('your.key')`

### 添加新 API 接口

1. 在 `src/shared/api/schemas.ts` 定义 Zod schema
2. 在 `src/shared/api/fileTalksApi.ts` 添加调用函数
3. 在组件中通过 `@tanstack/react-query` 使用

## 提交与评审流程

### 提交信息规范

- 使用句首大写的中文或英文简短描述
- 可选冒号补充细节
- 示例：`优化上传性能: 延迟懒加载历史面板`、`Add error retry mechanism`

### PR 要求

PR 应包含：
- 问题链接或背景说明
- 变更摘要
- 性能与可访问性评估
- 涉及 UI 时的截图/录屏

### 评审重点

- 是否满足核心五大原则（体验、性能、静态优先、类型安全、契约驱动）
- 翻译同步（en/zh）
- 类型与性能预算
- 契约更新
- 可访问性

## 前后端协作备忘

### 后端信息

- **后端项目路径**: `/Users/fangdajiang/projects/intelli-sight` (Spring Boot)
- **API 地址配置**: 前端通过 `import.meta.env.VITE_API_BASE_URL` 指向后端
- **响应格式**: 后端所有 REST 响应统一包裹在 `ApiResponse<T>` (`{ code, message, data }`)
- **前端处理**: 前端当前 Zod 契约均假定裸数据，需要在 BFF 或客户端完成解包和字段映射

### 鉴权方案

- **设备令牌**: 后端读取 `X-API-Token` 头
- **用户令牌**: 后端解析 `Authorization: Bearer <jwt>` 头
- **前端现状**: 目前把两类令牌都放在 Authorization，需补充头部分流或增加服务器中转

### 请求限流与配额

- 后端通过 `RequestLimitFilter` + `TokenCacheService` 执行限流与配额扣减
- 成功响应会透传 `X-Remaining-Requests` 头
- 前端 `sessionStore` 的配额状态应以该头/接口返回值为准

### API 对照与差异

| 前端调用（预期） | 后端实现 | 契约差异 / 处理要点 |
| --- | --- | --- |
| `POST /api/v1/tokens/device` (无 body) | `TokenController.generateDeviceToken` 要求 `DeviceRequest` | 需补充设备指纹 JSON；响应为 `ApiResponse<NonRegisterResponse>`，缺少 `tokenType`, `expiresAt`, `quota`，需在前端转换 |
| `POST /api/v1/auth/email/register` / `login` | `POST /api/v1/users/register` / `login` | 路径不同、响应嵌套；返回缺少 `tokenType`、`quota`，必须二次查询账户 |
| `GET /api/v1/quota` | 无对应端点 | 注册用户用 `GET /api/v1/accounts/balance`，设备令牌用 `POST /api/v1/tokens/check` |

### 协同建议

**前端侧**：
1. 引入轻量 API 适配层（或 Cloudflare Worker BFF）
2. 统一补齐 `DeviceRequest` 所需的 UA/Device 信息
3. 将 `ApiResponse` 展平成 Zod 契约约定的结构
4. 根据令牌类型自动选择 `Authorization` 或 `X-API-Token` 头

**后端侧**：
- 补齐缺失的 `quota` 等 REST 入口或提供兼容路由
- 保持文档、OpenAPI 与实现一致，降低前端 Hack 成本

## 重要提示

- WebSocket 连接生命周期至关重要，务必在 useEffect 中正确清理
- 会话状态会持久化，需测试刷新页面后的恢复场景
- 设备令牌在挂载时自动请求，但每个会话只请求一次
- API 地址必须通过环境变量配置
