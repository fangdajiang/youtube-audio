# Repository Guidelines

## 基本规则
- 总是用中文进行回复，保持专业且明确。必要时补充英文术语；说明需聚焦用户价值与性能影响。
- 任何新增文案必须同步 `en/zh` 双语翻译，遵循 i18next 键名约定并通过 `npm run lint` 校验。
- 禁止引入未审查的后端逻辑或泄露密钥；所有配置使用 `import.meta.env` 管理。
- 尽量避免编写兼容性补丁或历史平台分支。
- 变更讨论以用户价值和系统稳定性为核心，不扩散无关信息。
- 不要防御性编程。

## 项目定位
File Talks Website 交付一个部署于 Cloudflare Pages 的响应式前端，支持用户上传文档并与 AI 进行对话交流。支持访客模式（设备令牌）和注册用户模式，包含配额管理、WebSocket 实时通信和文档集合持久化功能。

## 核心原则
- 沉浸式体验与可及性：移动优先、WCAG 2.1 AA、Framer Motion 动画 ≤300 ms。
- 边缘性能：首屏压缩 JS ≤200 KB，超出 50 KB 功能需懒加载并配合资源预抓和 Web Vitals 上报。
- 静态优先：Vite 产出静态构建，通过 HTTPS API 交互，并提供离线排队与状态提示。
- 类型安全：TypeScript `strict`、函数式组件、Zustand 与 TanStack Query 分别负责客户端与服务端状态。
- 契约驱动异步：使用 `useMutation` 管理上传、轮询/流式获取处理状态，Zod 定义 API 模型且记录诊断信息。

## 结构地图
- `src/app`：全局布局、Provider、路由与国际化装配。
- `src/features`：以领域划分的工作流（上传、历史、性能监控等）。
  - `src/features/auth/` - 认证相关（登录、注册、兑换码）和 auth state
  - `src/features/chat/` - 聊天界面 (`ChatConsole`)
  - `src/features/upload/` - 文件上传界面 (`UploadDeck`)
  - `src/features/session/` - 主工作区协调器 (`SessionWorkspace`)
  - `src/features/history/` - 文档集合侧边栏 (`HistorySidebar`)
- `src/shared`：复用组件、hooks、工具与样式；禁止在特性目录散落私有样式。
  - `src/shared/api/` - API 客户端、schemas、WebSocket 连接
  - `src/shared/state/` - Zustand 全局状态管理
  - `src/shared/components/` - 共享 UI 组件
  - `src/shared/i18n/` - 国际化配置
  - `src/shared/storage/` - 持久化存储适配器
- `public/`：本地静态资源与 `public/locales/<lang>/translation.json`。

## 核心架构

### 状态管理（Zustand）

应用使用 **Zustand** 与持久化中间件管理全局状态：

1. **`sessionStore`** (`src/shared/state/sessionStore.ts`) - 管理认证令牌、用户信息、配额和当前会话描述符。持久化到 localStorage 键名 `'file-talks-session'`。

2. **`authStore`** (`src/features/auth/state/authStore.ts`) - 管理认证状态、用户邮箱/名称和认证表单草稿状态。使用 TTL (1 周) 持久化到 localStorage 键名 `'file-talks-auth'`。

3. **`chatHistoryStore`** (`src/shared/state/chatHistoryStore.ts`) - 存储每个会话 ID 的聊天消息历史。使用 TTL（用户 7 天，设备令牌 24 小时）持久化到 localStorage 键名 `'file-talks-chat-histories'`。

### WebSocket 实时通信

应用使用 **WebSocket 连接**在文件处理和聊天期间进行实时更新：

- **连接函数**: `connectSessionSocket()` 位于 `src/shared/api/sessionSocket.ts`
- **事件类型**: `upload-progress`, `assistant-message`, `session-ready`, `error`
- **生命周期**: 当 `activeSession.sessionId` 变化时 Socket 自动连接，会话变更时自动重连，清理时关闭

### API 客户端架构

所有 API 调用通过 `src/shared/api/fileTalksApi.ts` 统一处理：

- **HTTP 客户端**: `httpClient.ts` 处理基础 URL 解析（从 `VITE_API_BASE_URL`）、自动 JSON/FormData 序列化、auth token 注入和错误响应解析
- **Schema 验证**: 使用 Zod schemas (`schemas.ts`) 验证所有 API 响应
- **数据映射**: `tokenMappers.ts` 规范化后端响应格式到前端类型
- **路径别名**: `@/*` 映射到 `./src/*`（见 `tsconfig.json` 和 `vite.config.ts`）

### 会话生命周期

1. **设备令牌**: 首次访问时，如果没有令牌，自动通过 `requestDeviceToken()` 请求设备令牌
2. **会话启动**: 上传文件 → `startSession()` → 返回 `SessionDescriptor` → 存储到 `sessionStore.activeSession`
3. **WebSocket 设置**: 使用 `sessionId` 连接 socket → 接收 `session-ready` 事件 → 解锁聊天输入
4. **聊天循环**: 用户发送消息 → `sendChatMessage()` → WebSocket 发出 `assistant-message` → 追加到聊天历史
5. **会话结束**: 开始新会话或登出 → 对非持久化会话调用 `endSessionApi()` → 重置状态

### 工作流状态机

`SessionWorkspace` 管理工作流状态机：

1. **initializing** - 加载持久化状态或从 URL query 参数引导共享会话
2. **welcome** - 初始状态，显示 `UploadDeck`
3. **uploading** - 文件正在处理，显示 `ProgressPanel` 与阶段图片
4. **chatting** - 活跃聊天会话，显示 `ChatConsole`
5. **error** - 发生致命错误，显示错误消息和重试/刷新按钮

### 共享会话链接

应用支持通过 URL query 参数的**可分享会话链接**：

- **格式**: `?session={sessionId}&collection={encodedHint}`
- **Collection Hint**: Base64 编码的 `{collectionId}:{sessionId}`（用于恢复持久化集合）
- **引导逻辑**: 挂载时检查 URL 参数 → 如果存在 `?session=` 且无活动会话 → 尝试恢复集合或设置占位会话

### 国际化 (i18n)

使用 **react-i18next** 配合 HTTP backend：

- **支持语言**: 英语 (`en`)、中文 (`zh`)
- **翻译文件**: `public/locales/{lang}/translation.json`
- **配置**: `src/shared/i18n/config.ts` 配合 localStorage 检测 (`fileTalks.language`)
- **类型安全**: `src/shared/i18n/react-i18next.d.ts` 提供类型化翻译 schema

### 样式系统

- **Tailwind CSS** 在 `tailwind.config.ts` 中配置自定义主题扩展
- **自定义颜色**: AI 主题调色板 (`ai-surface`, `ai-primary`, `ai-text-primary` 等)
- **玻璃拟态**: `.glass-panel` 类提供模糊效果和发光边框
- **深色主题**: 应用默认使用深色背景 (`bg-gem-onyx`)

## 核心实现模式

### Zod 类型安全

所有 API 响应在映射到内部类型之前通过 Zod schema 验证。添加新 API 端点时：
1. 在 `src/shared/api/schemas.ts` 定义 Zod schema
2. 在 `fileTalksApi.ts` 创建映射函数，将后端结构转换为前端类型
3. 导出类型化的 API 函数

### 配额管理

配额在两个层级追踪：
- **设备令牌**: 有限的剩余请求次数，通过 `tokenStatusSchema` 追踪
- **用户账户**: 基于积分的余额系统，通过 `accountResponseSchema` 追踪

显示逻辑：访客配额在头部显示（`!isAuthenticated && quota?.remaining`），用户配额在个人资料下拉菜单显示（`isAuthenticated`）。

### 文档集合持久化

当认证用户上传文件时：
- **自动持久化**: `buildAutoPersistPreference()` 自动使用文档名创建新集合
- **恢复会话**: 可通过 `resumeCollectionSession(collectionId)` 恢复集合
- **限制**: 当前后端不支持创建/更新/删除操作（参见 `fileTalksApi.ts` 中的存根函数）

### 错误处理

两种错误显示模式：
- **内联错误** (`inlineErrorKey`): 非阻塞错误在当前 UI 中显示（如令牌请求失败）
- **致命错误** (`fatalErrorKey`): 全屏错误状态，显示重试/刷新按钮

错误键通过 i18n 文件中的 `errors.*` 命名空间翻译。

### TTL 存储

自定义存储适配器 (`src/shared/storage/createTTLJSONStorage.ts`) 封装 localStorage 并支持自动过期。用于认证和聊天历史持久化。

## 构建命令
- `npm run dev`／`npm run preview`：本地开发与构建后验证。
- `npm run build`：生成 Cloudflare Pages 产物，需在合并前通过。

## 编码与命名
- 组件使用 PascalCase，hooks、Zustand store 与局部变量使用 camelCase，生成资源与 Tailwind 图层使用 `kebab-case`。
- Tailwind + `clsx` 是默认样式方案；如需自定义 CSS，必须放置在共享层并说明理由。
- 保持显式状态流；外部请求失败时明确处理，所有异步分支提供用户友好的重试路径。

## 常见开发场景

### 添加新翻译

1. 在 `public/locales/en/translation.json` 添加键值
2. 在 `public/locales/zh/translation.json` 添加对应翻译
3. 如果添加嵌套命名空间，更新 `src/shared/i18n/resources.ts` 类型定义
4. 在组件中使用: `const { t } = useTranslation(); t('your.new.key')`

### 添加新 API 接口

1. 在 `src/shared/api/schemas.ts` 定义 Zod schema
2. 在 `src/shared/api/fileTalksApi.ts` 添加调用 `httpRequest()` 并用 schema 验证的函数
3. 在 React 组件中通过 `@tanstack/react-query` mutation 或 query hook 导入使用

### 修改会话工作流

主要编排逻辑在 `SessionWorkspace.tsx`。关键连接点：
- WebSocket 处理器：`connectSessionSocket()` 选项位于约 485 行
- 状态转换：搜索 `setStatus()` 调用以理解状态变化
- 会话引导：`bootstrapSharedSessionFromUrl()` 处理基于 URL 的会话初始化

### 添加新的上传进度阶段

1. 在 `src/shared/types/index.ts` 的 `UploadStageKey` 类型添加阶段键
2. 在 `progress.stages.*` 命名空间添加翻译
3. 可选：在 `SessionWorkspace.tsx` 的 `stageArtwork` 映射（约 66 行）添加图片 URL

## 提交与评审流程
- 提交信息使用句首大写的中文或英文简短描述，可选冒号补充细节，例如 `优化上传性能: 延迟懒加载历史面板`。
- PR 包含问题链接、变更摘要、性能与可访问性评估，以及涉及 UI 时的截图/录屏。
- 评审重点：是否满足章程五大原则、翻译同步、类型与性能预算、契约更新及可访问性。

## 前后端协作备忘
- File Talks 前端通过 `import.meta.env.VITE_API_BASE_URL` 指向 intelli-sight Spring Boot 后端（路径： /Users/fangdajiang/projects/intelli-sight）。
- 后端所有 REST 响应统一包裹在 `ApiResponse<T>` (`{ code, message, data }`) 中，而前端当前 Zod 契约均假定裸数据，需要在 BFF 或客户端完成解包和字段映射。
- 鉴权方案分设备令牌与用户令牌：后端对设备令牌读取 `X-API-Token`，对注册用户解析 `Authorization: Bearer <jwt>`；前端目前把两类令牌都放在 Authorization，需补充头部分流或增加服务器中转。
- 请求限流与配额扣减由后端的 `RequestLimitFilter` + `TokenCacheService` 执行，成功响应会透传 `X-Remaining-Requests`，前端 `sessionStore` 的配额状态应以该头/接口返回值为准。

### API 对照与差异
| 前端调用（预期） | FileTalks 实现 | 契约差异 / 处理要点 |
| --- | --- | --- |
| `POST /api/v1/tokens/device`（无 body） | `TokenController.generateDeviceToken` 要求 `DeviceRequest`（设备类型、型号、系统版本、deviceId 等） | 需补充设备指纹 JSON；响应为 `ApiResponse<NonRegisterResponse>`（`token`, `tokenExpiryTime`, `remainingRequests`…），缺少前端期望的 `tokenType`, `expiresAt`, `quota`，需在前端转换为 `TokenResponse` 并推导 `tokenType=device` 与配额结构 |
| `POST /api/v1/auth/email/register` / `login` | `POST /api/v1/users/register` / `login` 返回 `ApiResponse<RegisterResponse|LoginResponse>` | 路径不同、响应嵌套；Register/Login 返回 `token`, `balance`, `proxyUrl` 等，但无 `tokenType`、`quota`，必须二次查询账户或调用 `/api/v1/tokens/check` 补足 |
| `GET /api/v1/quota` | 无对应端点；注册用户可用 `GET /api/v1/accounts/balance`，设备令牌可用 `POST /api/v1/tokens/check` 读取剩余额度 | 前端 `useQuotaSync` 需改为按用户类型分别调用上述接口并归一化为 `quotaSchema` |
- 任何新增 API 如 Web Vitals 上报，应复用现有 `ApiResponse` 包装并在两仓同时更新契约，避免再度出现路径/字段偏差。

### 协同比例建议
- 在前端引入轻量 API 适配层（或 Cloudflare Worker BFF），负责：
  1. 统一补齐 `DeviceRequest` 所需的 UA/Device 信息；
  2. 将 `ApiResponse` 展平成 Zod 契约约定的结构；
  3. 根据令牌类型自动选择 `Authorization` 或 `X-API-Token` 头。
- 后端补齐缺失的 `quota` 等 REST 入口或提供兼容路由，有助于保持文档、OpenAPI 与实现一致，降低前端 Hack 成本。

## 重要提示

- **React 版本**: 应用使用 React 19.2.0，支持现代并发特性
- **WebSocket 生命周期**: 至关重要，务必在 useEffect hooks 中确保清理
- **会话持久化**: 会话状态跨页面重载持久化，需测试全新加载和水合场景
- **设备令牌**: 在挂载时自动请求，但每个会话只请求一次（通过 `autoDeviceTokenRequested` ref）
- **API 基础 URL**: 必须通过环境变量设置，无硬编码默认值

