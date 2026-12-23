# 产品功能与后端

> 从 CLAUDE.md 迁出的案例记录，按写入顺序排列，带日期的小节是当时的修复说明。
> 与代码不一致时以代码为准；发现过期内容直接改这里。

## 日志：每条只入缓冲一次，且不要用 unshift
- `ENABLE_VERBOSE_LOGGING = __DEV__`，release 版整条关闭，**不影响线上性能**。
- 但 dev 下曾经每条日志入缓冲**两遍**：`logWithTimestamp` 先 `addLogToBuffer`，
  随后的 `console.log` 又被 `interceptConsole` 劫持再写一次。缓冲统一由劫持层完成即可。
- `logBuffer.unshift` 在 1000 条数组上是 O(n)。改为 `push` + 超过 2 倍容量时裁剪，
  读取接口（`getAllLogs` / `getLogsByLevel` / `searchLogs` / `exportLogsAsText`）
  反转一次以保持"最新在前"的对外契约。
- 量级参考：真机实测约 0.6ms/条，一次完整处理约 400~500 条 ≈ 250~300ms，
  占 iOS 那 5 秒的 6%——是真开销，但**不是**两端差距的原因。

## 文本块状态传递
- 本地翻译 → 自动 AI 翻译链路必须**显式传递刚算好的文本块**（`checkAutoCloudTranslate(blocks)` → `handleTranslate(..., blocks)`）。
- 原因：`setTextBlocks` 之后 state 尚未提交，闭包里的 `textBlocks` 仍是合并前的旧数组；用旧数组发起云端翻译会把已合并的段落和已应用的颜色一起覆盖掉。

## 文本拷贝模式
- `TextBlock` 现携带 `originalTokens` / `translatedTokens`（见 `types/ai.ts`），开发时请保持 token 数据链完整。
- 进入拷贝模式请调用 `useGalleryState` 暴露的 `beginCopySelection`，该函数会根据当前可见层自动选择原文或译文。
- 复制逻辑集中在 `CopySelectionSheet` 与 `composeSelectedText`，如需扩展（例如增量选区、分享等）应复用现有工具，避免重复 token 化。

## 购买额度（2026-09-29）
- 设置页 `/screens/credits` 展示商店本地价格和余额；`expo-iap` 在根布局监听交易。在售商品 ID 为 `vip.phototalks.credits.150/350/600/1200`，中国大陆基准价 ¥9.9/19.9/29.9/49.9；商品目录由后端 `/phototalks/iap/catalog` 下发。50 档已于 2026-10-13 下架（后端仍可为已付款的 50 档订单验单入账，App Store Connect 中的该商品需手动下架）。Google Play 四档已于 2026-10-13 建成并启用（购买选项 `buy`，美元基准价 $0.99/2.99/3.99/6.99，Play 按地区自动换算）。App Store 沿用现有 174 个可售地区，不包含中国大陆；需在两个商店建立对应消耗型商品。
- 后端 `/api/v1/phototalks/iap` 提供商品表、账户令牌与余额、Apple JWS / Google Play 凭证验单。交易 ID 唯一入账，购买账户令牌须匹配当前用户；iOS 后端确认后 finish，Android 后端确认后 consume。启动和手动同步补处理未完成交易。
- 普通新账户按 `quota_config` 表中 `config_key=daily.request.limit.registered.REGISTERED` 的值一次性获得开户奖励，写入跨应用共用的 `accounts.balance`；变更此配置只影响后续开户，月度任务只重置统计，不修改余额。凭证账户保留自定义开户额度。游客仅用设备令牌的每日免费额度，用完需等次日重置；退出登录后可按该设备剩余额度使用。本地离线翻译不扣。旧账户余额保留为账户额度，历史数据无法准确区分其中的旧免费额度。配置 Google Play Developer API 服务账号与 Apple 应用 ID，并在双端沙盒验证购买、重复验单、恢复及退款。
- 2026-10-04 核查：生产库已有 `iap_transactions`；App Store Connect 已建立五档消耗型商品草稿及中英文说明，沿用 App 现有 174 个可售地区（不含中国大陆），除 50 档 Apple 无 ¥4.9 定价点待选择外，其余四档中国大陆基准价已设置。Google Play Console 尚无 PhotoTalks 商品，要求先上传带 `BILLING` 权限的版本。iOS 未完成订单同步要以交易 ID 找到含 JWS 的 StoreKit 交易；后端 PhotoTalks 验单同时支持 Sandbox 和 Production。Google Play 验单使用容器内 `GOOGLE_APPLICATION_CREDENTIALS` 指定的只读服务账号文件；部署和双端沙盒交易仍待完成。
- 2026-10-04 定价及退款决策：新五档取代旧四档，以中国大陆人民币为定价基准。退款不附加惩罚；需先追踪每笔购买被跨应用共用余额实际消耗的额度，再按未使用比例提供商店退款参考，并在商店确认退款后回收对应额度。当前未实现逐笔归属与自动退款回收。
- 2026-10-06 修复：内购依赖升级为 expo-iap 3.2.0（Apple 1.3.0 / Google 1.3.10），正确处理延迟付款、等待批准与验单超时。Google 先保存待确认订单，商店消费成功后才入账；后端每分钟补处理待确认订单。新内购记录逐笔消费，旧及赠送余额先用，再按商店购买时间扣新购买（共用余额中的 Retagger 新购买也参与）；历史余额和历史购买保持为旧额度。购买页显示消费归属、退款建议及商店申请入口，向 Apple 提供消费信息须用户勾选同意；Apple 签名退款通知及每 15 分钟的商店对账按实际退款比例回收，重复通知不重复扣减，Apple 退款撤销恢复对应额度。全额退款已用额度时允许余额为负，后续充值先抵扣欠额。正式发布脚本与 EAS production 固定正式环境及接口，避免本机 .env.local 的开发地址进入商店包。
- 2026-10-06 验收进度：Apple 50 档中国大陆基准价 ¥4.8 已保存并核实；基于生产现有版本构建的内购部署包通过 43 项后端回归，iOS Release 与 Android Release APK/AAB 构建通过，Android 签名及 16 KB 对齐检查通过。当前后端实现仅 `dev` 且无 `prod` 时接收测试订单。Apple App Review 与 TestFlight 使用 Sandbox，生产拒绝测试订单会阻断其购买；正式服务使用独立测试余额的方案待用户确认。Google 服务账号已创建，JSON 密钥、Play 应用权限及 Apple 内购 .p8 尚未完成；生产部署、商店商品元数据与双端真实商店交易/退款验收仍待完成。

**后端项目**：`/Users/fangdajiang/projects/intelli-sight`

## 实时译移除（2026-09-28）

- 移除实时译 Tab、视频帧识别与跟踪、专属覆盖层、OpenCV 和 worklets-core 依赖。保留静态拍照所需的 VisionCamera，关闭视频帧处理器；选图、拍照、历史与设置继续使用原有公共流程。依赖变化须重新编译原生应用。

## 静态图片处理性能（2026-09-28）

- 取消小字触发的高分辨率追加 OCR，维持现有 1200 工作图及语种/云端路由，接受小字遗漏。
- 前景取色按采样阶段批量提交，iOS/Android 每批共享一次图片读取和颜色分析器；仅可疑颜色进入原有补采阶段。不同图片不共享采样队列，不改变颜色判定规则。新增原生批量接口需要重新编译。
- 取色和合并完成后，擦除与翻译并行；擦除不再重复提取已获得且未使用的前景色。擦除计划与译文内容无关，原文重绘和译文切换复用底图。两者均完成才发布底图和文字，切图后旧任务不提交。
- 自动化回归验证批次调用数、条件补采、并发图片隔离和擦除计划稳定性；实际端到端耗时与峰值内存须真机测量，不以 JS 测试耗时代替。

## 图库手动旋转移除（2026-09-28）

- 移除图片查看界面的手动旋转按钮及旋转预览、确认/取消与重新处理流程；分享入口移至原旋转按钮位置。

## AI译响应完整性与部分重试（2026-09-28）

- 云端响应逐项校验 ID、唯一性与非空译文；在总请求预算内，格式错误重试整批一次，缺失或无效条目只重试对应项；默认请求总数最多 4 次。
- 重试后仍失败的条目保留原文并提示用户，可手动重试未译项；不完整历史不命中完整结果缓存。原文与译文相同仍作为有效结果，不触发重试。
- 列表的 `partial` 只表示条目结果不一致（如一项译出、一项原样返回或缺模型），不等于未完成：提示、重试与缓存完整性一律按展开后条目是否 `failed` 判断（`failedTranslationIndices`）。
- 2026-10-07：IntelliSight 将客户端 `translation` 原文字段转换为模型提示词使用的 `text`；翻译调用启用供应商的 JSON 输出约束，内部对象封装还原为客户端数组协议。移除猜测补括号、替换转义字符的 JSON 修补，校验整数 ID、唯一性和完整响应；保留后端一次自动重试及失败不扣额度。最终失败界面使用本地化提示，解析器细节记录到技术日志。后端改动需要部署生效。
- 翻译失败响应的 `errorMessage` 用于友好提示，`errorDetail` 保留校验原因供技术日志使用；客户端记录 HTTP 状态、业务状态及已有 `X-Request-Id`，后端失败日志记录同一请求 ID，便于关联定位。

## Google 原生登录（2026-10-05）

- Google Cloud 项目为 `phototalks`（编号 `290114158953`）。iOS 使用 Google Sign-In SDK，Android 使用 Credential Manager，仅请求 `openid`、`email`、`profile`。
- `.env` 中的 `EXPO_PUBLIC_GOOGLE_CLIENT_ID_IOS` 是原生 iOS Client ID；`EXPO_PUBLIC_GOOGLE_SERVER_CLIENT_ID_IOS/ANDROID` 分别对应 IntelliSight 的 `phototalks-google-ios-prod`、`phototalks-google-android-prod` 记录。服务端以 `google_oauth_client_configs` 为配置来源，手机端不配置 Secret，不使用全局 Client ID 或其他平台的值。
- iOS 回调 scheme 由 `app.config.ts` 根据原生 Client ID 生成，已同步到 `ios/PhotoTalks/Info.plist`；改动后须重新编译。Android 本地发布与 Google Play 新旧签名已登记；现有调试签名的“包名＋SHA-1”被旧客户端占用，调试登录仍待定位处理。
- 本地数据库与 `.env` 已匹配；`.env.local` 当前指向本地后端。线上使用前须同步线上对应记录，真机完整登录尚待验收。

## 译图保存与历史重建（2026-10-09）

- 历史保存、自动保存相册与图库分享共用 `ImageViewer.captureTranslatedImage`：确认同一原图及文字内容、底图已加载、全部普通/绕图文字已提交原生布局，再经过绘制帧截图。移除固定延迟及截图重试；等待超时或切图不会保存涂抹底图为译图，截图失败仍存原图和文字数据并提示。
- 截图捕获完整图片内容节点，不包含父级缩放/平移；图库分享按当前视图：译文视图截图译图，原图视图直接分享原图文件（2026-10-22 起不再切回译文）。译图和缩略图每次使用新 URI，历史更新后清理旧译图/缩略图，避免图片解码缓存继续显示旧图。
- 同一图片且语言一致的完整历史译文可直接重新排版、截图并更新记录，不调用翻译 API。历史大图左上角提供“重新生成图片”，使用存储的原图、文字、坐标尺寸重建；不重新 OCR 或翻译，无法恢复已删除的原图或缺失的坐标数据。
- JS/TS 修改，无新增原生接口。需双端真机验收：慢速文字测量、绕图/列表/原文回显、原图切换后分享、缩放后导出、切图取消及旧空白历史重建。
- 历史重建走 `replaceTranslatedImage`：只换译图与缩略图，翻译时间和列表位置不变（`saveTranslation` 的覆盖更新表示重新翻译，会把记录移到最前）。超出 500 条上限被挤出的记录连同三份图片文件一起删除。
- `HistoryItem` 的 memo 比较必须包含图片 URI：重建保留 id、换新 URI 并删除旧文件，只比 id 会继续显示旧缩略图、保存已删除的旧译图。列表项高度随屏宽变化，不提供 `getItemLayout`。
- `HistoryGalleryViewer` 的 key 只用图片列表签名：react-native-image-zoom-viewer 自己跟随 `index` 翻页，把 `currentIndex` 放进 key 会让每次滑动都重建查看器（闪黑、丢预加载与缩放）。查看器是全屏 Modal，根部 Snackbar 被盖住，重建结果用查看器内的 `notice` 显示。无 `containerSize` 的早期记录不显示重建按钮。
- 大图放大时单击先缩回原大小，未放大时单击才关闭：缩放比例取自库的 `onMove` 回报，复位用库的实例方法 `resetImageByIndex`（瞬时复位，库未提供带动画的接口）；翻页时把离开的那张一并复位。


## 译图截图的 Tab 生命周期（2026-10-09）

- 运行日志显示截图等待期间切换历史 Tab，15 秒后渲染等待超时。当前 bottom-tabs 默认分离离开的页面；仅保持 React 挂载不足以保证原生排版事件继续。`ImageCaptureProvider` 在 AI 译请求到历史写入结束、分享/重建截图期间保护当前 Tab，按引用计数释放；Tab 栏暂时变淡并取消 Tab 点击，成功/失败均恢复。相机失焦停止与应用后台图片释放逻辑不变。
- 普通文字以字号测量结果在同次布局提交中的状态报告就绪，移除额外透明标记的 onLayout 依赖；绕图文字仍使用原生 onFit。超时日志逐项记录底图加载、文字布局、尺寸、源图和请求文字匹配状态。未通过真机复测。

## 系统分享入口与图库分享原图（2026-10-22）

- 图库分享按当前所见：译文视图截图合成译图；原图视图（点按图片切换）直接分享原图文件——选图链路的工作副本，与译图同分辨率、已剥离 EXIF，不切换视图、不删除该文件。此前一律先切回译文再截图，原图视图点分享会跳回译文并发出译图（`hooks/useGalleryShare.ts`）。
- iOS Share Extension 写入 App Group 队列后以 `photo-talks://share` 拉起宿主 App；此前分享面板关闭后什么都不发生，要手动打开 App 才处理，与 Android 直接进入 App 不对等。iOS 18 起旧的 `openURL:` 被强制返回 NO，必须经响应链调用 `openURL:options:completionHandler:`（扩展中被标为不可用，只能经运行时调用）。这是非公开途径，存在审核与未来系统版本失效的风险。`app/+native-intent.tsx` 把该 URL 改写为主界面，否则 expo-router 落到 +not-found。
- Android `SharedImageStorage.trim` 曾用 `CopyOnWriteArrayList` 的迭代器删除（不支持 remove），队列超过 5 张未消费的分享时 `onNewIntent` 崩溃，改为按下标删除。
- 双端需重新编译原生；真机验收：相册/截图/其他 App 分享单图后自动进入主界面并处理（冷启动与后台两种状态）、原图视图分享原图、译文视图分享译图。

## 启动与点击响应（2026-11-24）

- 开屏不再有最短展示时长，也没有 JS 海报层。揭开条件是 i18n、主题、首次设置都已确定，且主界面完成布局；首次安装要等向导的 Modal 真正显示。6 秒上限只防渲染出错，必须长于 i18n 的 5 秒超时。
- 冷启动 `/` 落在空白的 `app/index.tsx`，i18n 就绪后 replace 到主界面，这次 replace 关闭转场。运行中收到的根链接由 `+native-intent` 改写到主界面，不能进 index。
- 按设备语言预配置只在向导待显示或用户主动重置时运行，否则每次启动都会把手动选择的界面语言写回系统语言。
- `lucide-react-native` 的总入口会执行全部约 1660 个图标模块，由 `scripts/babel-plugin-lucide-direct.js` 改写为单文件引入；Metro 转换缓存感知不到 Babel 插件变化，改插件要递增 `metro.config.js` 的 `cacheVersion`。
- 已知尺寸的大图不调 `Image.getSize`（Android 上是一次完整解码），EXIF 方向用原生压缩输出校正。
- 启动时的联网工作（2026-12-15）：设备 token 申请、`/tokens/check`、健康检查、商店连接（StoreKit / Play Billing）与内购补单、登录后的余额与商品表，都等开屏揭开后的下一帧（`markStartupSettled`，`services/startupReadiness.ts`）才开始，不和首屏抢 JS 线程与网络；Play Integrity 头跟着 token 请求一起推迟。`tokenService.getRemainingRequests()` 只读当前值，不再顺手触发初始化，初始化只由根布局发起。语言配置只读本地存储，不再排在联网之后。
- 与后端的 token 请求统一 10 秒超时（含读响应体）。RN 的 fetch 没有自带超时：iOS 默认等 60 秒，Android 的 OkHttp 超时为 0，会一直挂着，网络差时 AI 译一直显示不可用。
- 界面语言包按需加载：启动只解析当前语言、`zh`（回退）与 `en`（`BilingualText` 固定取英文），其余语言在 `changeAppLanguage` 切换时加载；绕过它直接调 `i18n.changeLanguage` 会拿不到文案。界面语言变化只靠 i18next 的 `languageChanged` 事件同步，不轮询。
- `[perf]` 日志的启动节点从 RN 运行时初始化算起，不含点图标到进程启动。完整冷启动：Android 用 `adb shell am force-stop vip.phototalks.app` 后 `adb shell am start -W -n vip.phototalks.app/.MainActivity` 看 `TotalTime`；iOS 用 Instruments 的 App Launch 模板。对比一律用 Release 包。
- 翻译开关默认值（两端一致）：本地翻译默认开启（此前默认关闭，新用户选图后只识别不翻译、也不提示下载模型）；自动 AI 翻译默认开启但只在联网时生效。没动过开关的老用户升级后本地翻译同样变为开启。开着自动 AI 翻译时若在设置页遇到网络中断，开关会被写成关闭并保持，不会在网络恢复后自动打开。

## 购买额度：从 AGENTS.md 迁入的逐日记录
- 2026-10-04 核查：生产库已有 `iap_transactions` 表；App Store Connect 已建立五档消耗型商品草稿及中英文说明，按 App 现有的 174 个地区设置可售（不含中国大陆），150/350/600/1200 档已设置中国大陆基准价，50 档待选择 Apple 可用的 ¥4.8 或 ¥5.0。Google Play Console 的 PhotoTalks 商品数为 0，要求先上传带 `BILLING` 权限的版本才能创建商品。iOS 同步未完成订单时须按交易 ID 从 StoreKit 全部交易取得 JWS；后端同时验证 Sandbox 与 Production 签名。Google Play 验单凭据由生产容器的 `GOOGLE_APPLICATION_CREDENTIALS` 指向服务器只读密钥目录中的服务账号文件。上述变更尚需部署及双端沙盒验收。
- 2026-10-04 定价更新：以 50/150/350/600/1200 五档替换原四档；退款不加额外惩罚，按订单未使用比例向商店提出退款建议，以商店实际结果为准。现有共用余额不记录逐笔消费归属，退款核算与回收仍待实现。
- 2026-10-06 修复：内购依赖升级为 expo-iap 3.2.0（Apple 1.3.0 / Google 1.3.10），正确处理延迟付款、等待批准与验单超时。Google 先保存待确认订单，商店消费成功后才入账；后端每分钟补处理待确认订单。新内购记录逐笔消费，旧及赠送余额先用，再按商店购买时间扣新购买（共用余额中的 Retagger 新购买也参与）；历史余额和历史购买保持为旧额度。购买页显示消费归属、退款建议及商店申请入口，向 Apple 提供消费信息须用户勾选同意；Apple 签名退款通知及每 15 分钟的商店对账按实际退款比例回收，重复通知不重复扣减，Apple 退款撤销恢复对应额度。全额退款已用额度时允许余额为负，后续充值先抵扣欠额。正式发布脚本与 EAS production 固定正式环境及接口，避免本机 .env.local 的开发地址进入商店包。
- 2026-10-06 验收进度：Apple 50 档中国大陆基准价 ¥4.8 已保存并核实；基于生产现有版本构建的内购部署包通过 43 项后端回归，iOS Release 与 Android Release APK/AAB 构建通过，Android 签名及 16 KB 对齐检查通过。当前后端实现仅 `dev` 且无 `prod` 时接收测试订单。Apple App Review 与 TestFlight 使用 Sandbox，生产拒绝测试订单会阻断其购买；正式服务使用独立测试余额的方案待用户确认。Google 服务账号已创建，JSON 密钥、Play 应用权限及 Apple 内购 .p8 尚未完成；生产部署、商店商品元数据与双端真实商店交易/退款验收仍待完成。
