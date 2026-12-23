# Repository Guidelines

## 基本规则
- 总是用中文进行回复，保持专业且明确。必要时补充英文术语；说明需聚焦用户价值与性能影响。
- 任何新增文案必须同步 `en/zh` 双语翻译，遵循 i18next 键名约定并通过 `npm run lint` 校验。
- 禁止引入未审查的后端逻辑或泄露密钥；所有配置使用 `import.meta.env` 管理。
- 尽量避免编写兼容性补丁或历史平台分支。
- 变更讨论以用户价值和系统稳定性为核心，不扩散无关信息。
- 不要防御性编程。

## 项目定位
Photo Studio Website 交付一个部署于 Cloudflare Pages 的响应式前端，支持用户上传照片并执行 AI 风格迁移。

## 核心原则
- 沉浸式体验与可及性：移动优先、WCAG 2.1 AA、Framer Motion 动画 ≤300 ms。
- 边缘性能：首屏压缩 JS ≤200 KB，超出 50 KB 功能需懒加载并配合资源预抓和 Web Vitals 上报。
- 静态优先：Vite 产出静态构建，通过 HTTPS API 交互，并提供离线排队与状态提示。
- 类型安全：TypeScript `strict`、函数式组件、Zustand 与 TanStack Query 分别负责客户端与服务端状态。
- 契约驱动异步：使用 `useMutation` 管理上传、轮询/流式获取处理状态，Zod 定义 API 模型且记录诊断信息。

## 结构地图
- `src/app`：全局布局、Provider、路由与国际化装配。
- `src/features`：以领域划分的工作流（上传、历史、性能监控等）。
- `src/shared`：复用组件、hooks、工具与样式；禁止在特性目录散落私有样式。
- `public/`：本地静态资源与 `public/locales/<lang>/translation.json`。

## 构建命令
- `npm run dev`／`npm run preview`：本地开发与构建后验证。
- `npm run build`：生成 Cloudflare Pages 产物，需在合并前通过。

## 编码与命名
- 组件使用 PascalCase，hooks、Zustand store 与局部变量使用 camelCase，生成资源与 Tailwind 图层使用 `kebab-case`。
- Tailwind + `clsx` 是默认样式方案；如需自定义 CSS，必须放置在共享层并说明理由。
- 保持显式状态流；外部请求失败时明确处理，所有异步分支提供用户友好的重试路径。

## 提交与评审流程
- 提交信息使用句首大写的中文或英文简短描述，可选冒号补充细节，例如 `优化上传性能: 延迟懒加载历史面板`。
- PR 包含问题链接、变更摘要、性能与可访问性评估，以及涉及 UI 时的截图/录屏。
- 评审重点：是否满足章程五大原则、翻译同步、类型与性能预算、契约更新及可访问性。

## 前后端协作备忘
- Photo Studio 前端通过 `import.meta.env.VITE_API_BASE_URL` 指向 intelli-sight Spring Boot 后端（路径： /Users/fangdajiang/projects/intelli-sight）。
- 后端所有 REST 响应统一包裹在 `ApiResponse<T>` (`{ code, message, data }`) 中，而前端当前 Zod 契约均假定裸数据，需要在 BFF 或客户端完成解包和字段映射。
- 鉴权方案分设备令牌与用户令牌：后端对设备令牌读取 `X-API-Token`，对注册用户解析 `Authorization: Bearer <jwt>`；前端目前把两类令牌都放在 Authorization，需补充头部分流或增加服务器中转。
- 请求限流与配额扣减由后端的 `RequestLimitFilter` + `TokenCacheService` 执行，成功响应会透传 `X-Remaining-Requests`，前端 `sessionStore` 的配额状态应以该头/接口返回值为准。

### API 对照与差异
| 前端调用（预期） | PhotoTalks 实现 | 契约差异 / 处理要点 |
| --- | --- | --- |
| `POST /api/v1/tokens/device`（无 body） | `TokenController.generateDeviceToken` 要求 `DeviceRequest`（设备类型、型号、系统版本、deviceId 等） | 需补充设备指纹 JSON；响应为 `ApiResponse<NonRegisterResponse>`（`token`, `tokenExpiryTime`, `remainingRequests`…），缺少前端期望的 `tokenType`, `expiresAt`, `quota`，需在前端转换为 `TokenResponse` 并推导 `tokenType=device` 与配额结构 |
| `POST /api/v1/auth/email/register` / `login` | `POST /api/v1/users/register` / `login` 返回 `ApiResponse<RegisterResponse|LoginResponse>` | 路径不同、响应嵌套；Register/Login 返回 `token`, `balance`, `proxyUrl` 等，但无 `tokenType`、`quota`，必须二次查询账户或调用 `/api/v1/tokens/check` 补足 |
| `GET /api/v1/styles` | `GET /api/v1/image-styles`，返回 `ApiResponse<List<ImageStyleProfileResponse>>` (`styleCode`, `displayName`, `description`, `active`) | 要将 `styleCode` 映射到前端的 `StyleOption.id`，`displayName`→`name`，并过滤 `active=false` 项 |
| `POST /api/v1/transforms`（FormData: `styleId`, `image`，Authorization Bearer 头） | `POST /api/v1/image-styles/transform`，字段 `styleCode`, `image`; 设备令牌走 `X-API-Token` | 响应直接携带 `base64Image`（同步产物），而前端契约期望队列 ID/轮询流（`transformId`, `status`）；需调整 UX 或引入任务队列层 |
| `GET /api/v1/quota` | 无对应端点；注册用户可用 `GET /api/v1/accounts/balance`，设备令牌可用 `POST /api/v1/tokens/check` 读取剩余额度 | 前端 `useQuotaSync` 需改为按用户类型分别调用上述接口并归一化为 `quotaSchema` |
- 任何新增 API 如 Web Vitals 上报，应复用现有 `ApiResponse` 包装并在两仓同时更新契约，避免再度出现路径/字段偏差。

### 协同比例建议
- 在前端引入轻量 API 适配层（或 Cloudflare Worker BFF），负责：
  1. 统一补齐 `DeviceRequest` 所需的 UA/Device 信息；
  2. 将 `ApiResponse` 展平成 Zod 契约约定的结构；
  3. 根据令牌类型自动选择 `Authorization` 或 `X-API-Token` 头。
- 后端补齐缺失的 `styles`, `transforms`, `quota` 等 REST 入口或提供兼容路由，有助于保持文档、OpenAPI 与实现一致，降低前端 Hack 成本。
