# Opus 5.6 规则体检报告（2026-12-23）

状态：**只出方案，原文件一个都没改。** 全部差异在同目录的 `全部改动.patch`，改后的完整文件在 `staged/`。

## 一、先看结论

- 全局规则很短，不拖速度，但缺你要的 4 条新规。
- 旧债主要在 `photo-talks` 和 `intelli-sight` 的斜杠命令里：两个仓库共 20 份命令内容两两相同，另有 2 份 GitHub 命令。
- 方案涉及 34 个文件，删 2333 行，加 235 行。删掉的行有 98% 在这些命令里；命令只在你手动输入时才加载，所以这部分改善的是命令效果，**不会让日常会话变快**。
- 你清单里有几类问题，这台 Mac 上没找到，见第三节，我没有为了凑数去删。

## 二、盘点：哪些东西会影响我

| 类别 | 位置 | 情况 |
|---|---|---|
| 全局规则 | `~/.claude/CLAUDE.md`、`~/AGENTS.md` | 两份内容完全相同 |
| 项目规则 | `~/projects` 下各仓库的 `CLAUDE.md`、`AGENTS.md` | 仓库有 `CLAUDE.md` 时，我默认不读它的 `AGENTS.md`；`AGENTS.md` 主要给 Codex 等工具用 |
| `CLAUDE.local.md`、`.claude/rules/` | 无 | 主目录下没找到（没搜 `~/Library` 等系统目录） |
| 斜杠命令 | `photo-talks` 13 个，`intelli-sight` 10 个 | 旧债最多 |
| Skills | `~/.claude/skills`，另有插件和云端同步的 | 自有的约 8 个，其余是 Cloudflare、Orca 等第三方 |
| Subagent | 无自定义 | |
| Hooks | `~/.claude/settings.json`，17 类事件 | Orca 和 rex 写入；抽测 3 类事件，每次约 10 毫秒 |
| MCP | 3 个项目登记了本地 MCP（serena、xiaohongshu ×2），`n8n-local` 有 `.mcp.json`，其余是网页端连接器 | |
| 自动记忆 | `~/.claude/projects/*/memory/`，69 个文件 | 都是项目事实和你的明确要求 |
| 权限白名单 | 各仓库 `settings.local.json` | 见 B1 |

## 三、清单里有、但这台 Mac 上没有的问题

- **旧 Claude 模型 ID**：你自己的规则和配置里没有。唯一一处在 Anthropic 官方 skill-creator 的示例里，云端同步，不归你改。
- **废弃的 thinking 参数、过高的默认 effort**：都没有配置。Opus 5.6 默认就是 `medium`。
- **"先把图转成文字再分析"**：没找到。
- **全局"极简/省字数"规则**：没有。只有 kiro 命令里有一条"绝对最少代码"，已包含在 A2。
- **直接调用 Claude API 的代码**：在主要项目的源码和配置里没搜到，所以 `stop_reason` 规则目前是预防性的。

## 四、方案 A：回复"执行"就会改的

### A1　全局 CLAUDE.md　【新增】

原有内容一字不动，加上优先级声明、推进边界和 4 条新规。

- 多 Agent 一条：你没有自定义 subagent，但装了 Orca 的多 Agent 工具，所以加上。
- Effort 一条只是提醒。真正切换要靠 `/effort`，或命令、Skill 文件头的 `effort:`，规则文字切换不了。
- 安全红线也只是文字约束，强制拦截要靠权限设置，见 B1。

```diff
--- a/.claude/CLAUDE.md
+++ b/.claude/CLAUDE.md
@@ -5,3 +5,24 @@
   无论对话多长、是否经过上下文压缩、工具输出或摘要是不是英文，都不能改用英文回复
   （2026-12-03 用户再次要求：曾在长对话后期误用英文回复）。
 - 选用模型与工具时优先免费、开源的。
+- 我当次对话里的指令优先级最高，高于本文件、项目规则和 Skill；冲突时照我当次说的做。
+
+## 自主推进与停下
+- 我交代的任务，范围内可撤回的步骤（读、改文件、跑测试、本地构建）直接做完再汇报；小的信息缺口用合理假设补上，并在汇报里写明。
+- 这些操作先得到我确认：改动或外传密钥、删库或清空数据、永久删除文件、付款、对外发布（推送、开 PR、发评论或消息、部署、提审）。我在当次请求里已明确要做的，视为已确认，只限所说的对象。
+- 不同方案会明显改变结果时，给出推荐并问我一次。
+
+## 验证
+- 用证据说明完成：测试通过数、改前改后的数据或截图；没验证的写明。
+- 每次改动后针对改动范围跑一次测试，已通过的不反复重跑；改动较大或较多时才全量重跑。
+- 高风险变更（数据迁移、支付、登录鉴权、发布脚本）放行前按需充分复核。
+- 顺手发现的无关问题列在回复末尾，不擅自改。
+
+## 多 Agent
+- 保持独立判断：其他 Agent 的意见是要核对的线索，不因为对方反对就推翻已验证的结论；有新证据才改。
+
+## Effort
+- 日常任务用 medium。遇到架构设计、疑难排查、高风险重构，而当前档位偏低时，提醒我用 `/effort high`。
+
+## 调用 Claude 的自动化代码
+- 先检查 `stop_reason` 再用结果：`refusal`、`schema_enforcement_failed`、`max_tokens` 都要有处理分支，不把被拦截或截断的响应当成功。
```

### A2　斜杠命令　【改写】

在能查到的会话记录里没有使用痕迹，但两个仓库都有 `.kiro/specs/` 成果，所以改写而不删除。前 9 个命令两边同样改；下面给改后全文，逐行删除内容见 `全部改动.patch`。

**`think-harder`**（54 → 14 行）：原来规定四阶段分析套路，还要求"展示推理过程"，后者在 5.6 上可能触发拒答。改成只说要什么结论和依据，并设 `effort: high`。

````markdown
---
description: 深入分析一个复杂问题
argument-hint: [问题]
effort: high
---

深入分析：**$ARGUMENTS**

目标是一个我能直接据此行动的结论。回答里要有：

- 结论和推荐做法，放在最前面
- 支撑结论的关键依据（代码位置、数据、文档），区分已核实和推测
- 认真比较过的其他方案，以及没选它们的原因
- 最可能让这个结论出错的地方，以及怎样验证
````

**`think-ultra`**（125 → 16 行）：七阶段加七段模板，大半与具体问题无关。保留 `ultrathink`，设 `effort: xhigh`。

````markdown
---
description: 对最复杂、代价最高的问题做彻底分析
argument-hint: [问题]
effort: xhigh
---

ultrathink：**$ARGUMENTS**

用于决定难以撤回或影响面很大的问题，一般问题用 `/think-harder`。回答里要有：

- 结论、推荐做法和把握程度，放在最前面
- 问题本身是否问对了：隐含的假设、更好的问法
- 关键依据，区分已核实和推测；能用实验、查代码或查文档核实的先核实
- 至少两个真正不同的方案，按同一组标准比较
- 主要失败方式、对应的预防办法，以及出现什么信号时应该改主意
- 可执行的下一步
````

**`reflection`、`reflection-harder`**：原来每条建议都停下等你，还要输出整份 CLAUDE.md。改成一次列完，你选定后一次改完。

````markdown
---
description: 根据本次会话改进 CLAUDE.md
argument-hint: none
allowed-tools: Read, Edit, Bash(git:*)
---

对照本次会话和仓库根目录的 CLAUDE.md，找出值得改的规则：我纠正过你的地方、规则之间的冲突、过期内容、缺失的项目事实。

一次列出全部建议，每条给出对应的会话依据和 diff。删减和新增同样重要；只写从代码里看不出来的内容。没有值得改的就直说。

等我选定后一次改完，只改选中的条目，不提交。
````

````markdown
---
description: 复盘本次会话并沉淀经验
argument-hint: none
allowed-tools: Read, Write, Edit, Bash(git:*)
---

复盘本次会话，只留下以后的会话用得上、并且从代码和 git 历史里看不出来的内容：

- 问题的真正根因和有效的解法，附相关文件
- 我表达过的偏好，附原话
- 走过的弯路和已排除的方案
- 有用的命令、环境限制

每条注明建议放在哪里：CLAUDE.md、`docs/`、代码注释，或不必保存。要写进文件的给出 diff，一次列完，等我选定后再改。没有内容的类别不写。
````

**`kiro/*` 五个**：每个都重复约 40 行"你是 Kiro"的身份和文风；调用不存在的 `userInput` 工具；每份文档反复要批准；做完一个任务就停；还规定"你没要求就不跑测试"，与 photo-talks 的必跑检查冲突。改后保留文档路径、EARS 格式、章节和任务格式，只在需求初稿后停一次。轻松的语气保留在 `vibe` 里。

````markdown
---
description: 从一个想法产出需求、设计和任务清单
argument-hint: [功能名或想法]
---

为 **$ARGUMENTS** 写一套完整的功能规格，放在 `.kiro/specs/{feature_name}/`（`feature_name` 用 kebab-case），文档用我使用的语言。

依次产出三份文档：

1. `requirements.md`：简介，加编号的需求。每条需求包含用户故事（As a / I want / so that）和 EARS 格式的验收标准（WHEN / IF … THEN [系统] SHALL …），覆盖边界情况和技术约束。
2. `design.md`：要求见 `.claude/commands/kiro/design.md`。
3. `tasks.md`：要求见 `.claude/commands/kiro/task.md`。

需求直接写出初稿，不先逐条提问；拿不准的地方列成待定项并给出建议。

**停下的节点只有一个**：需求初稿写完后给我确认，因为后面全部依赖它。确认后连续完成设计和任务清单再汇报。设计中发现需求有缺口时，小缺口补上并说明，会改变范围的再问我。

本命令只产出文档，不实现功能；实现用 `/kiro:execute`。

完成的标准：每条需求都能在设计里找到对应，并至少被一个任务引用。
````

````markdown
---
description: 根据需求文档产出功能设计
argument-hint: [功能名]
---

根据 `.kiro/specs/{feature_name}/requirements.md` 为 **$ARGUMENTS** 写设计文档，保存为同目录的 `design.md`。需求文档不存在时先告诉我。

先查清相关代码和外部资料再下笔，调研结论直接写进设计并附来源，不另建调研文件。

文档包含：Overview、Architecture、Components and Interfaces、Data Models、Error Handling、Testing Strategy。关键决定写明理由；关系复杂时用 Mermaid 图。

完成的标准：每条需求都有对应的设计。写完一次汇报，列出需要我拍板的决定和你的推荐。
````

````markdown
---
description: 根据设计文档产出实现任务清单
argument-hint: [功能名]
---

根据 `.kiro/specs/{feature_name}/` 下的 `requirements.md` 和 `design.md`，为 **$ARGUMENTS** 写 `tasks.md`。设计文档不存在时先告诉我。

格式：编号的复选框清单，最多两级（1、1.1）。每个任务写明要做出什么、涉及哪些文件或组件、对应哪几条需求（引用到具体的验收标准）、用什么测试证明完成。

只列写代码、改代码和写测试的任务，不列部署、用户验收、推广等。按顺序做时每一步都能运行，尽早验证核心功能，没有接不上的代码。

完成的标准：所有需求都被任务覆盖。本命令不实现功能；实现用 `/kiro:execute`。
````

````markdown
---
description: 执行功能规格里的任务
argument-hint: [功能名] [任务编号，可选]
---

执行 `.kiro/specs/{feature_name}/tasks.md` 里的任务：**$ARGUMENTS**

先读同目录的 `requirements.md`、`design.md` 和 `tasks.md`。

- 我指定了任务编号，就完成这些任务（含子任务），不做其他任务。
- 我只给了功能名，就从第一个未完成的任务起连续做下去。
- 每完成一个任务，对照它引用的验收标准，跑与改动相关的测试，通过后勾选复选框。
- 需要改需求或设计才能继续时停下问我；其余情况做完再汇报。
- 我只是在询问任务情况时，直接回答，不动代码。

汇报：完成了哪些任务、测试结果、与设计不一致的地方、剩余任务。
````

````markdown
---
description: 轻松、直接的结对开发
argument-hint: [问题或任务]
---

**$ARGUMENTS**

像熟悉的开发搭档那样说话：放松、友好、直接，讲事实，不夸张，不说教。

提问就直接回答；任务就做到能用为止，只写需要的代码，并跑与改动相关的测试。
````

**`gh/fix-issue`**（仅 photo-talks）：原来固定新建分支、每步提交、自动开 PR，与你"直接在 main 上开发"的要求冲突。改成目标加验收证据，对外动作先给你看。

````markdown
---
description: 修复 GitHub issue
argument-hint: [issue 编号]
allowed-tools: Write, Edit, Read, LS, Glob, Grep, Bash(gh:*), Bash(git:*), Bash(npm:*)
---

修复 GitHub issue $ARGUMENTS。用 `gh issue view` 读 issue，并查相关的历史 PR、`docs/notes/` 和代码。

目标：找到根因并修复，不只是让症状消失。

验收证据：

- 一个修复前失败、修复后通过的测试；确实写不出来时说明原因
- `CLAUDE.md` 要求的检查通过，附结果
- 界面改动列出需要我在真机上看的点

分支和提交按本仓库习惯。推送、开 PR、在 issue 下回复之前先给我看内容，等我确认。
````

**`gh/review-pr`**（仅 photo-talks）：原来会直接把评论发到 GitHub。改成你选定后才发；命令参考保留。

```diff
--- a/projects/photo-talks/.claude/commands/gh/review-pr.md
+++ b/projects/photo-talks/.claude/commands/gh/review-pr.md
@@ -6,31 +6,14 @@
 
 # Review PR
 
-You are an expert code reviewer. Follow these steps to review github PR $ARGUMENTS:
+审查 GitHub PR $ARGUMENTS。没给编号时列出打开的 PR 让我选。
 
-1. If no PR number is provided in the args, use Bash(`gh pr list`) to show open PRs
-2. If a PR number is provided, use Bash(`gh pr view $ARGUMENTS`) to get PR details
-3. Use Bash(`gh pr diff $ARGUMENTS`) to get the diff
-4. Analyze the changes and provide a thorough code review that includes:
-    - Overview of what the PR does
-    - Analysis of code quality and style
-    - Specific suggestions for improvements
-    - Any potential issues or risks
-5. Providing code review comments with suggestions and required changes only:
-    - DONOT comment what the PR does or summarize PR contents
-    - ONLY focus on suggestions, code changes and potential issues and risks
-    - USE Bash(`gh api repos/OWNER/REPO/pulls/PR_NUMBER/comments`) to post your review comments
+看正确性、安全、性能、测试覆盖，以及是否符合本仓库的 `CLAUDE.md`。需要时读 diff 之外的相关代码来确认问题是否成立。
 
-Keep your review concise but thorough. Focus on:
+先在对话里给我结果：每条写明文件和行号、什么情况下会出错、建议怎么改，按严重程度排序，并标明已确认还是推测。只写问题和建议，不复述 PR 内容；没有问题就直说。
 
-- Code correctness
-- Following project conventions
-- Performance implications
-- Test coverage
-- Security considerations
+评论会公开发布：等我选定要发哪几条后，再用下面的命令发到对应行。
 
-Format your review with clear sections and bullet points.
-
 ## gh command reference
 
 ```sh
```

### A3　`bigdaddy-story-reel`　【改写】

正文按云端环境写，路径在这台 Mac 上都不存在。改成本机路径，成片放到你其他宣传片所在的 `big-daddy-dashboard/video/`。画面、文案、配乐规则不动。改后的渲染脚本已在临时目录试跑，16 张画面都正常出图；整片渲染和配音没试。

```diff
--- a/.claude/skills/bigdaddy-story-reel/SKILL.md
+++ b/.claude/skills/bigdaddy-story-reel/SKILL.md
@@ -5,8 +5,8 @@
 
 # BigDaddy 剧情式竖屏宣传片
 
-参考成片：`/mnt/project-files/video/bigdaddy-ai-filter.mp4`（只有字幕）、`bigdaddy-ai-filter-vo.mp4`（带旁白）。
-参考工程：`/mnt/project-files/video/ai-filter-reel/`，包括 `src/` 画面、配乐和渲染，`vo/` 旁白，以及 README 里的复现命令。
+参考工程：本 skill 目录下的 `template/`（AI 智能过滤片），包括 `src/` 画面、配乐和渲染，`vo/` 旁白，以及 README 里的复现命令。
+下文的 `$V` 指 `~/projects/big-daddy/big-daddy-dashboard/video`，成片、脚本和工程都放这里（已被 .gitignore，不进仓库）。
 每做一条新片，都先复制这套工程再改，不要从零开始写。
 
 本 skill 只管“剧情式”风格：真实家长困境 → 产品出场 → 2 到 3 个功能证据 → 口号。如果要做的是界面演示、单纯功能巡览，就不适用。
@@ -18,11 +18,11 @@
 - 只读产品代码，不改代码、不提交、不推送。
 
 ## 1. 先查事实，再写脚本
-1. 读项目记忆和 `/mnt/project-files/video/` 下已有的脚本，不要重复已经讲过的卖点。
+1. 读项目记忆和 `$V` 下已有的脚本，不要重复已经讲过的卖点。
 2. 产品事实只从仓库取：功能对应的组件放在 `src/pages/Dashboard/components/`，界面文案取自 `src/locales/zh/translation.json`。任务里点名的文件可能已经被删掉，用 `git log --all -- '*文件名*'` 查去向，再在回复里说明。
 3. 画面里出现的界面文字，尽量原样用翻译文件里的文案。示意数据（例如“检查 32 次”“腾讯会议误报”）要在交付时说明是示意。
 4. 红线：不说“拦截/屏蔽”，除非这个功能真的会阻止，而 AI 过滤和防沉迷规则都只提醒；不说“偷偷监控”，因为孩子的 Mac 上会显示提示；不说“100% 识别”；产品只支持 Mac。
-5. 脚本写到 `/mnt/project-files/video/<主题>-script.md`，内容依次是：
+5. 脚本写到 `$V/<主题>-reel/script.md`，内容依次是：
    - 一句话卖点。
    - 结构表：钩子 0–3 秒、冲突 3–8 秒、功能 8–21 秒、口号 21–25 秒。
    - 分镜表：时间、画面、字幕、音效。
@@ -36,16 +36,17 @@
 **冲突**讲家长的两难，例如截图太多看不过来、不看又不放心。
 **功能段**用“安静 vs 开口”这类对比，每个镜头只证明一件事。
 
-## 2. 搭工程（不要放进仓库目录）
+## 2. 搭工程
 ```bash
-W=/tmp/claude-0/<主题>-reel && mkdir -p $W/{out,frames} && cp -r /mnt/project-files/video/ai-filter-reel/src $W/ && cd $W
+V=~/projects/big-daddy/big-daddy-dashboard/video
+W=$V/<主题>-reel && mkdir -p $W/{out,frames} && cp -r ~/.claude/skills/bigdaddy-story-reel/template/{src,vo} $W/ && cd $W
 npm init -y >/dev/null && npm i playwright-core @fontsource/noto-sans-sc
 cp -r node_modules/@fontsource/noto-sans-sc/files src/fonts
 for w in 400 500 700 900; do sed "s#./files/#./fonts/#g" node_modules/@fontsource/noto-sans-sc/$w.css; done > src/fonts.css
-python3 -m pip install -q numpy
+python3 -c "import numpy"   # 缺了就在 $W 里建 venv 再装
 ```
-`render.mjs` 从 `/opt/node22/lib/node_modules/playwright` 引入 Playwright，用的浏览器是 `/opt/pw-browsers/chromium-1194/chrome-linux/chrome`。如果路径不同，先用 `ls /opt/pw-browsers` 确认再改。
-**坑**：不要写 `cd X && (a) & (b)` 这种后台并行，第二个子 shell 不会进入 X，会把大文件解压进仓库。每条命令都写绝对路径，做完跑一次 `git status`，确认仓库是干净的。
+`render.mjs` 用工程里的 `playwright-core`，默认调用本机的 Google Chrome；要换浏览器时设 `CHROME_PATH=<可执行文件路径>`。
+**坑**：不要写 `cd X && (a) & (b)` 这种后台并行，第二个子 shell 不会进入 X，会把大文件解压到别处。每条命令都写绝对路径，做完跑一次 `git status`，确认没有多出文件。
 
 ## 3. 时间线（音画共用）
 - 改 `src/make_timeline.py`，它会生成 `timeline.json` 和 `timeline.js`。默认 120 BPM，一拍 0.5 秒；场景切换和关键事件都落在拍点上。
@@ -86,7 +87,7 @@
 
 ## 6. 渲染与自查
 1. 先出联系表：运行 `GUIDES=1 src/contact.sh`，默认取 16 个时间点（也可以自己传）。逐张看，确认字幕没有被遮挡、内容没有压进安全区、元素没有越出屏幕、文字能读完、第一帧有字幕。有问题就单独渲染那几帧（`node src/render.mjs stills 1.75,12.6`），改好再看。
-2. 渲染全片：`node src/render.mjs video 60 > out/render.log`，放到后台跑，25 秒片子大约要 9 分钟，跑之前先更新状态清单。只改了一段的话，用 `OUT=out/seg.mp4 node src/render.mjs video 60 <起> <止>` 单独渲染那一段，再用 concat 重新编码拼回去。
+2. 渲染全片：`node src/render.mjs video 60 > out/render.log`，放到后台跑，25 秒片子大约要 5–9 分钟。只改了一段的话，用 `OUT=out/seg.mp4 node src/render.mjs video 60 <起> <止>` 单独渲染那一段，再用 concat 重新编码拼回去。
 3. 合成音轨：`-c:v copy -af "loudnorm=I=-14:TP=-2.5:LRA=11" -c:a aac -b:a 192k -movflags +faststart`。用 ffprobe 核对帧数、时长、音轨都在，响度约 -14 到 -16 LUFS，真峰值 ≤ -1 dBTP，并且整片能完整解码。
 4. 检查音画同步：在成片里按帧号抽出关键事件那几帧，确认画面和时间线一致。
 5. 我听不到声音。交付时必须说明“混音没有真人听过”，并请用户戴耳机听一遍。
@@ -94,15 +95,15 @@
 ## 7. 普通话旁白（用户要的时候再做）
 > 用 Gemini TTS 配音（效果更自然、本机可直接用）时，改参考 `gemini-voiceover` skill，下面 Kokoro 离线方案只在无法联网或没有 key 时使用。
 
-- 这个环境里，Bing TTS 和 HuggingFace 都被代理拦了，PyPI 和 GitHub release 可以用：
+- 安装（在工程的 venv 里）：
 ```bash
-python3 -m pip install -q sherpa-onnx soundfile
+pip install -q sherpa-onnx soundfile
 curl -sSLO https://github.com/k2-fsa/sherpa-onnx/releases/download/tts-models/kokoro-multi-lang-v1_0.tar.bz2
 curl -sSLO https://github.com/k2-fsa/sherpa-onnx/releases/download/asr-models/sherpa-onnx-paraformer-zh-2023-09-14.tar.bz2
 ```
   两个包都要用 `tar xjf` 解压。
 - 声音：Kokoro v1.0，sid 50（zm_yunxi，男声，Apache-2.0）。不要用 MeloTTS，它会把“偷玩”“点一下”读错。
-- 复制 `ai-filter-reel/vo/vo2.py` 和 `lines2.json`。每句写 `[起点, 最晚结束, 文案]`，脚本会自动调整语速（上限 1.3 倍），并用 paraformer-zh 回读核对，结果写到 `placed.json`。
+- 改工程里的 `vo/vo2.py` 和 `vo/lines2.json`。每句写 `[起点, 最晚结束, 文案]`，脚本会自动调整语速（上限 1.3 倍），并用 paraformer-zh 回读核对，结果写到 `placed.json`。
 - 文案规则：
   - 旁白尽量和字幕一致。窗口太短时，先删掉逗号或删字，不要把语速提到 1.3 倍以上。
   - 否定词开头的短句，语速快了“不”会被吞掉，比如“不看”会变成“我看”。这类句子要保留“不看吧”这样的完整说法。
@@ -111,13 +112,11 @@
 - 混音：在 TTS 目录运行 `bash vo/mix.sh <music.wav> <video_noaudio.mp4> <输出.mp4>`。片长不是 25 秒时，先设好 `DUR`。脚本会把 BGM 降 4dB，用 sidechain 在旁白出现时自动压低，再做整体 loudnorm。最后把成片转成 16k 单声道，按 `placed.json` 的时间窗口用 ASR 逐句回读，确认混音后旁白依然清楚。
 
 ## 8. 交付
-- 成片放 `/mnt/project-files/video/bigdaddy-<主题>.mp4`；如果有旁白版，命名为 `bigdaddy-<主题>-vo.mp4`。
-- 工程（不含 node_modules 和字体）复制到 `/mnt/project-files/video/<主题>-reel/`：包括 `src/`、`vo/`、`contact-sheet.png`，以及写明复现命令和自查记录的 README。
-- 回复用 `attached_outputs` 附上 MP4 和联系表，内容按顺序写：
+- 成片放 `$V/<主题>-reel/out/bigdaddy-<主题>.mp4`；如果有旁白版，命名为 `bigdaddy-<主题>-vo.mp4`。
+- 工程里留下 `src/`、`vo/`、`contact-sheet.png`，以及写明复现命令和自查记录的 README。
+- 回复里附上 MP4 和联系表，内容按顺序写：
   1. 需要用户做的事（听混音、确认英文读音）。
   2. 已经检查过的项目。
   3. 示意数据。
   4. 可以怎么改。
 - 在项目记忆里补一句：这条片子讲了哪个功能、文件放在哪里。
-## 在本机使用
-本包的 `template/` 是 ai-filter-reel 工程的副本（含 `vo/mix.sh`）。在本机用时，把文中 `/mnt/project-files/video/ai-filter-reel/` 换成本 skill 目录下的 `template/`；`render.mjs` 里的 Playwright 与 Chromium 路径改成本机路径。
```

```diff
--- a/.claude/skills/bigdaddy-story-reel/template/src/render.mjs
+++ b/.claude/skills/bigdaddy-story-reel/template/src/render.mjs
@@ -1,9 +1,9 @@
 // 用法：node src/render.mjs stills 0,1.6,...   |  node src/render.mjs video 60 [from] [to]
-import { chromium } from '/opt/node22/lib/node_modules/playwright/index.mjs';
+import { chromium } from 'playwright-core';
 import { spawn } from 'node:child_process';
 import path from 'node:path';
 const [mode, arg, from = '0', to] = process.argv.slice(2);
-const browser = await chromium.launch({ executablePath: '/opt/pw-browsers/chromium-1194/chrome-linux/chrome' });
+const browser = await chromium.launch(process.env.CHROME_PATH ? { executablePath: process.env.CHROME_PATH } : { channel: 'chrome' });
 const page = await browser.newPage({ viewport: { width: 1080, height: 1920 } });
 page.on('pageerror', e => { console.error('PAGEERR', e.message); process.exit(1); });
 await page.goto('file://' + path.resolve('src/index.html') + '?export=1' + (process.env.GUIDES ? '&guides=1' : ''));
```

```diff
--- a/.claude/skills/bigdaddy-story-reel/template/src/contact.sh
+++ b/.claude/skills/bigdaddy-story-reel/template/src/contact.sh
@@ -1,6 +1,6 @@
 #!/bin/bash
 # 联系表：16 个时间点，4x4
-cd /tmp/claude-0/vid
+cd "$(dirname "$0")/.." && mkdir -p frames out
 T=${1:-"0.8,1.75,2.6,3.5,4.9,6.3,7.6,9.6,12.6,15.2,16.6,17.5,18.6,19.9,22.4,24.9"}
 node src/render.mjs stills $T || exit 1
 args=""; f=""; n=0; lay=""
```

### A4　`scripture-slides`　【改写】

它让我用 `pdftoppm` 出图，而 `worship-slides` 记录了这个工具会丢掉所有中文字。统一用后者的脚本。

```diff
--- a/.claude/skills/scripture-slides/SKILL.md
+++ b/.claude/skills/scripture-slides/SKILL.md
@@ -127,9 +127,10 @@
 export PATH="/Applications/LibreOffice.app/Contents/MacOS:$PATH"
 ```
 
-Then follow the pptx skill's standard "Converting to Images" steps
-(`soffice --headless --convert-to pdf`, then `pdftoppm -jpeg -r 150`) and
-view the resulting JPEGs. Pay special attention to:
+Then render the slides with
+`python3 ~/.claude/skills/worship-slides/scripts/render_slides.py out.pptx 1,2,3 /tmp/qa`
+(LibreOffice must be on PATH: `/Applications/LibreOffice.app/Contents/MacOS`) and view the images. Don't use `pdftoppm`: on these Chinese decks poppler can
+silently drop every Chinese glyph. Pay special attention to:
 - Text overflowing the body placeholder or running into the background art
 - The verse number + text still reading as one cohesive block
 - Title unchanged across every slide
```

### A5　项目规则里的冲突和失效内容　【改写】

**自相矛盾**：基本规则写"不要防御性编程"，后文又要求"防御性错误处理"。保留你的规则，改后文。ReTagger 那句原意有两种读法，我按"评审时挑出多余的防御代码"理解。

```diff
--- a/projects/ReTagger/CLAUDE.md
+++ b/projects/ReTagger/CLAUDE.md
@@ -49,7 +49,7 @@
 ## 协作与评审
 - **迭代节奏**：功能切分以完整用户路径或核心服务变更为单位，提交前确保上下游影响已评估。
 - **变更叙述**：提交信息保持简洁、中文、面向结果；描述场景、调整的模块以及对用户的直接收益。
-- **评审重点**：关注架构契合度、并发安全、数据落盘策略、防御性编程；对潜在风险提出阻塞性意见。
+- **评审重点**：关注架构契合度、并发安全、数据落盘策略，以及是否混入不必要的防御性代码；对潜在风险提出阻塞性意见。
 
 - **文档同步**：若约束或技术栈发生变更，优先更新 `AGENTS.md`、`CLAUDE.md` 这两份文档，确保项目定位、架构原则与流程要求完全一致。
 
```

```diff
--- a/projects/file-talks-website/CLAUDE.md
+++ b/projects/file-talks-website/CLAUDE.md
@@ -106,7 +106,7 @@
 - **局部变量**: camelCase
 - **生成资源与 Tailwind 图层**: kebab-case
 - **样式方案**: Tailwind + `clsx` 是默认方案；如需自定义 CSS，必须放置在 `src/shared/` 并说明理由
-- **状态流**: 保持显式状态流与防御性错误处理，所有异步分支提供用户友好的重试路径
+- **状态流**: 保持显式状态流；外部请求失败时明确处理，所有异步分支提供用户友好的重试路径
 
 ## 核心实现模式
 
```

```diff
--- a/projects/file-talks-website/AGENTS.md
+++ b/projects/file-talks-website/AGENTS.md
@@ -148,7 +148,7 @@
 ## 编码与命名
 - 组件使用 PascalCase，hooks、Zustand store 与局部变量使用 camelCase，生成资源与 Tailwind 图层使用 `kebab-case`。
 - Tailwind + `clsx` 是默认样式方案；如需自定义 CSS，必须放置在共享层并说明理由。
-- 保持显式状态流与防御性错误处理，所有异步分支提供用户友好的重试路径。
+- 保持显式状态流；外部请求失败时明确处理，所有异步分支提供用户友好的重试路径。
 
 ## 常见开发场景
 
```

```diff
--- a/projects/photo-studio-website/AGENTS.md
+++ b/projects/photo-studio-website/AGENTS.md
@@ -31,7 +31,7 @@
 ## 编码与命名
 - 组件使用 PascalCase，hooks、Zustand store 与局部变量使用 camelCase，生成资源与 Tailwind 图层使用 `kebab-case`。
 - Tailwind + `clsx` 是默认样式方案；如需自定义 CSS，必须放置在共享层并说明理由。
-- 保持显式状态流与防御性错误处理，所有异步分支提供用户友好的重试路径。
+- 保持显式状态流；外部请求失败时明确处理，所有异步分支提供用户友好的重试路径。
 
 ## 提交与评审流程
 - 提交信息使用句首大写的中文或英文简短描述，可选冒号补充细节，例如 `优化上传性能: 延迟懒加载历史面板`。
```

**youtube-audio**：`--limit` 参数在代码里不存在；测试是否依赖 OSS，两份文件说法不一。

```diff
--- a/projects/youtube-audio/AGENTS.md
+++ b/projects/youtube-audio/AGENTS.md
@@ -8,8 +8,8 @@
 
 ## 构建、测试与本地开发
 - `go build -o bin/ya main.go`：生成本地可执行文件；如在 Apple Silicon 上交叉编译请附加 `CGO_ENABLED=0 GOOS=linux GOARCH=amd64`，同时确认 `yt-dlp` 已安装在 `$PATH`。
-- `go run main.go run -m latest`：拉取订阅播放列表最近的音轨；改用 `-m single <youtube-url>` 针对单条视频，开发调试时可结合 `--limit` 减少请求量。
-- `go test ./...`：覆盖 `pkg/` 全部单元测试，是提交前的最低要求；如修改外部依赖适配层，请补充 mock，确保 CI 不依赖真实 Telegram 或 OSS。
+- `go run main.go run -m latest`：拉取订阅播放列表最近的音轨；改用 `-m single <youtube-url>` 针对单条视频，开发调试时用它减少请求量。
+- `go test ./...`：覆盖 `pkg/` 全部单元测试，是提交前的最低要求；如修改外部依赖适配层，请补充 mock，确保 CI 不依赖真实 Telegram 或 OSS。现状：`pkg/handler` 的测试在 `init()` 里读取 OSS，本地运行需要有效的阿里云凭证。
 - `docker build -t youtube-audio:latest -f Dockerfile .`：构建与生产一致的镜像，可用于部署或回归测试；若计划推送镜像，请先执行 `packer build deploy/packer/local.json` 完成内置依赖写入。
 
 ## 代码风格与命名规范
```

**intelli-sight**：引用的 `PRODUCTION_LOGGING_CONFIG.md` 不存在；"不要 migrations"容易被理解成不许用 Flyway；邮件配置写了两遍；内购表已在 `init.sql` 基线里，不必每次部署前手动跑脚本。

```diff
--- a/projects/intelli-sight/AGENTS.md
+++ b/projects/intelli-sight/AGENTS.md
@@ -41,10 +41,10 @@
 
 ## Security & Configuration
 - Never commit secrets; derive `.env` from `.env.template`.
-- Review `PRODUCTION_LOGGING_CONFIG.md` and `docs/SYSTEM_ARCHITECTURE.md` when touching auth, rate limiting, or logging.
+- Review `docs/SYSTEM_ARCHITECTURE.md` when touching auth, rate limiting, or logging.
 
 ## Architecture Principles
-- Do not preserve backward compatibility. Remove obsolete paths instead of adding compatibility layers, fallbacks, or migrations.
+- Do not preserve backward compatibility. Remove obsolete paths instead of adding compatibility layers, fallbacks, or compatibility migrations. Database schema changes still go through Flyway (`src/main/resources/db/flyway/`).
 - Choose the simplest implementation that fully meets the current requirements. Avoid speculative abstractions, configuration, and indirection.
 - Grow the system in layers. Start from the smallest version that works end to end, and add each new capability on top of a product that already works. Never trade a working product for unfinished complexity.
 - Keep components modular and concerns clearly separated.
```

```diff
--- a/projects/intelli-sight/CLAUDE.md
+++ b/projects/intelli-sight/CLAUDE.md
@@ -140,7 +140,7 @@
 - `GET /purchases`: per-purchase consumption and unused-ratio refund estimates, with no penalty.
 - `POST /purchases/{transactionId}/refund-consent`: the owning user controls sharing Apple consumption information.
 - `POST /apple/notifications`: public, Apple-signed V2 refund/consumption notifications. Configure this URL in App Store Connect. Store reconciliation runs every 15 minutes.
-- Old/gift credits are spent first, then newly tracked IAP credits across apps in store purchase-time order. Deploy `src/main/resources/db/migrations/2026-10-06_phototalks_iap.sql` before the new backend; historical records remain untracked and balances are preserved.
+- Old/gift credits are spent first, then newly tracked IAP credits across apps in store purchase-time order. The IAP tables are already in the `init.sql` baseline; only a pre-Flyway database needs `db/migrations/2026-10-06_phototalks_iap.sql` (see Database). Historical records remain untracked and balances are preserved.
 - Apple reconciliation/consumption feedback needs an In-App Purchase `.p8` key, key ID and issuer ID. Google verification/consumption/order lookup needs a Play-authorized service account JSON. Set the variables in `.env.template`; production mounts `/etc/intelli-sight/keys` read-only.
 - Local transaction tests and release builds have passed. Production deployment and actual store purchase/refund acceptance remain pending; sandbox balance handling, negative balances after refunds and the Apple 50-credit price still need confirmation.
 
@@ -193,16 +193,6 @@
 - **Rate limiting**: Max 3 token requests per hour per user
 - **HTML templates**: Professional email design with Thymeleaf
 - **Frontend integration**: Direct API access for verification and reset flows
-
-### Configuration
-```bash
-AS_MAIL_SENDER_HOST=smtp.gmail.com
-AS_MAIL_SENDER_PORT=465  # Use 465 for SSL, 587 for TLS
-AS_MAIL_SENDER_USER=your_email@gmail.com
-AS_MAIL_SENDER_PASSWORD=your_app_password
-AS_MAIL_SENDER_AUTH=true
-APP_FRONTEND_BASE_URL=https://your-app.com
-```
 
 ### Password Requirements
 - Minimum 8 characters
```

**photo-talks**：`AGENTS.md` 规定不追加带日期的记录，却有 4 条，其中"五档"与后来下架 50 档不一致。原文一字不改地移到 `docs/notes/`。

```diff
--- a/projects/photo-talks/AGENTS.md
+++ b/projects/photo-talks/AGENTS.md
@@ -181,12 +181,8 @@
 - 设置页进入额度商店，显示商店返回的本地价格；登录用户购买 150/350/600/1200 额度，中国大陆基准价格为 ¥9.9/19.9/29.9/49.9（50 档已于 2026-10-13 下架，后端仍为已付款订单验单）。App Store 沿用现有 174 个可售地区，不包含中国大陆。同一账户的 `balance` 在不同应用间共用；每次成功的云端 OCR 或翻译请求消耗 1 额度，本地离线翻译不扣减。
 - 普通新账户开户时，从 `quota_config` 表中 `config_key=daily.request.limit.registered.REGISTERED` 的值一次性赠送额度并存入跨应用共用的 `accounts.balance`；修改该配置只影响后续开户，不补发给旧账户。月度统计重置不改余额。游客只使用设备令牌的每日免费额度，用完需等次日重置；登录账户不能消费游客免费额度，退出登录后可按该设备的剩余额度继续使用。购买凭证由后端向 Apple / Google 验证，交易 ID 唯一入账；iOS 验单后结束交易，Android 由后端消费。启动和手动同步可补处理未完成购买。
 - 上线前在 App Store Connect 与 Google Play Console 建立相同商品 ID，并配置 Google Play Developer API 服务账号。旧账户的现有余额保留为充值余额，因为历史数据无法准确区分已购与旧免费额度。双端须重新编译并完成沙盒购买、断网恢复、重复验单与退款验收。
-- 2026-10-04 核查：生产库已有 `iap_transactions` 表；App Store Connect 已建立五档消耗型商品草稿及中英文说明，按 App 现有的 174 个地区设置可售（不含中国大陆），150/350/600/1200 档已设置中国大陆基准价，50 档待选择 Apple 可用的 ¥4.8 或 ¥5.0。Google Play Console 的 PhotoTalks 商品数为 0，要求先上传带 `BILLING` 权限的版本才能创建商品。iOS 同步未完成订单时须按交易 ID 从 StoreKit 全部交易取得 JWS；后端同时验证 Sandbox 与 Production 签名。Google Play 验单凭据由生产容器的 `GOOGLE_APPLICATION_CREDENTIALS` 指向服务器只读密钥目录中的服务账号文件。上述变更尚需部署及双端沙盒验收。
-- 2026-10-04 定价更新：以 50/150/350/600/1200 五档替换原四档；退款不加额外惩罚，按订单未使用比例向商店提出退款建议，以商店实际结果为准。现有共用余额不记录逐笔消费归属，退款核算与回收仍待实现。
+- 逐日的核查、定价和验收记录见 `docs/notes/product-and-backend.md`。
 
-- 2026-10-06 修复：内购依赖升级为 expo-iap 3.2.0（Apple 1.3.0 / Google 1.3.10），正确处理延迟付款、等待批准与验单超时。Google 先保存待确认订单，商店消费成功后才入账；后端每分钟补处理待确认订单。新内购记录逐笔消费，旧及赠送余额先用，再按商店购买时间扣新购买（共用余额中的 Retagger 新购买也参与）；历史余额和历史购买保持为旧额度。购买页显示消费归属、退款建议及商店申请入口，向 Apple 提供消费信息须用户勾选同意；Apple 签名退款通知及每 15 分钟的商店对账按实际退款比例回收，重复通知不重复扣减，Apple 退款撤销恢复对应额度。全额退款已用额度时允许余额为负，后续充值先抵扣欠额。正式发布脚本与 EAS production 固定正式环境及接口，避免本机 .env.local 的开发地址进入商店包。
-- 2026-10-06 验收进度：Apple 50 档中国大陆基准价 ¥4.8 已保存并核实；基于生产现有版本构建的内购部署包通过 43 项后端回归，iOS Release 与 Android Release APK/AAB 构建通过，Android 签名及 16 KB 对齐检查通过。当前后端实现仅 `dev` 且无 `prod` 时接收测试订单。Apple App Review 与 TestFlight 使用 Sandbox，生产拒绝测试订单会阻断其购买；正式服务使用独立测试余额的方案待用户确认。Google 服务账号已创建，JSON 密钥、Play 应用权限及 Apple 内购 .p8 尚未完成；生产部署、商店商品元数据与双端真实商店交易/退款验收仍待完成。
-
 ### API架构
 - **认证服务**：设备token管理、用户注册/登录、OAuth（Google/Apple）、账户删除
 - **翻译服务**：AI翻译(`/api/v1/requests/translate`)
```

```diff
--- a/projects/photo-talks/docs/notes/product-and-backend.md
+++ b/projects/photo-talks/docs/notes/product-and-backend.md
@@ -99,3 +99,9 @@
 - 界面语言包按需加载：启动只解析当前语言、`zh`（回退）与 `en`（`BilingualText` 固定取英文），其余语言在 `changeAppLanguage` 切换时加载；绕过它直接调 `i18n.changeLanguage` 会拿不到文案。界面语言变化只靠 i18next 的 `languageChanged` 事件同步，不轮询。
 - `[perf]` 日志的启动节点从 RN 运行时初始化算起，不含点图标到进程启动。完整冷启动：Android 用 `adb shell am force-stop vip.phototalks.app` 后 `adb shell am start -W -n vip.phototalks.app/.MainActivity` 看 `TotalTime`；iOS 用 Instruments 的 App Launch 模板。对比一律用 Release 包。
 - 翻译开关默认值（两端一致）：本地翻译默认开启（此前默认关闭，新用户选图后只识别不翻译、也不提示下载模型）；自动 AI 翻译默认开启但只在联网时生效。没动过开关的老用户升级后本地翻译同样变为开启。开着自动 AI 翻译时若在设置页遇到网络中断，开关会被写成关闭并保持，不会在网络恢复后自动打开。
+
+## 购买额度：从 AGENTS.md 迁入的逐日记录
+- 2026-10-04 核查：生产库已有 `iap_transactions` 表；App Store Connect 已建立五档消耗型商品草稿及中英文说明，按 App 现有的 174 个地区设置可售（不含中国大陆），150/350/600/1200 档已设置中国大陆基准价，50 档待选择 Apple 可用的 ¥4.8 或 ¥5.0。Google Play Console 的 PhotoTalks 商品数为 0，要求先上传带 `BILLING` 权限的版本才能创建商品。iOS 同步未完成订单时须按交易 ID 从 StoreKit 全部交易取得 JWS；后端同时验证 Sandbox 与 Production 签名。Google Play 验单凭据由生产容器的 `GOOGLE_APPLICATION_CREDENTIALS` 指向服务器只读密钥目录中的服务账号文件。上述变更尚需部署及双端沙盒验收。
+- 2026-10-04 定价更新：以 50/150/350/600/1200 五档替换原四档；退款不加额外惩罚，按订单未使用比例向商店提出退款建议，以商店实际结果为准。现有共用余额不记录逐笔消费归属，退款核算与回收仍待实现。
+- 2026-10-06 修复：内购依赖升级为 expo-iap 3.2.0（Apple 1.3.0 / Google 1.3.10），正确处理延迟付款、等待批准与验单超时。Google 先保存待确认订单，商店消费成功后才入账；后端每分钟补处理待确认订单。新内购记录逐笔消费，旧及赠送余额先用，再按商店购买时间扣新购买（共用余额中的 Retagger 新购买也参与）；历史余额和历史购买保持为旧额度。购买页显示消费归属、退款建议及商店申请入口，向 Apple 提供消费信息须用户勾选同意；Apple 签名退款通知及每 15 分钟的商店对账按实际退款比例回收，重复通知不重复扣减，Apple 退款撤销恢复对应额度。全额退款已用额度时允许余额为负，后续充值先抵扣欠额。正式发布脚本与 EAS production 固定正式环境及接口，避免本机 .env.local 的开发地址进入商店包。
+- 2026-10-06 验收进度：Apple 50 档中国大陆基准价 ¥4.8 已保存并核实；基于生产现有版本构建的内购部署包通过 43 项后端回归，iOS Release 与 Android Release APK/AAB 构建通过，Android 签名及 16 KB 对齐检查通过。当前后端实现仅 `dev` 且无 `prod` 时接收测试订单。Apple App Review 与 TestFlight 使用 Sandbox，生产拒绝测试订单会阻断其购买；正式服务使用独立测试余额的方案待用户确认。Google 服务账号已创建，JSON 密钥、Play 应用权限及 Apple 内购 .p8 尚未完成；生产部署、商店商品元数据与双端真实商店交易/退款验收仍待完成。
```

## 五、保留不动的

| 对象 | 理由 |
|---|---|
| 中文回复、优先免费开源 | 你的明确偏好 |
| `~/AGENTS.md` | 与全局规则重复，但只有 533 字节，而且可能有其他工具在读 |
| `photo-talks/CLAUDE.md` | 规则都带原因和踩坑记录，测试已按改动类型分级 |
| `vocal-song-synth`、`guitar-tab-transcription`、`worship-slides`、`motion-reel`、`gemini-voiceover`、`lemo-opuscar-promo-reel` | 步骤多，但写的是实测经验、量化指标和你的选择，不是空泛流程 |
| 69 个自动记忆文件 | 项目事实和你的明确要求 |
| `eureka`、`cc/create-command` 命令 | 你主动调用的文档模板，影响小；后者只看了开头 |
| `chromium`、`big-daddy-*`、`poc/*` 等其余项目规则 | 基本是项目事实；`chromium/CLAUDE.md` 有些旧日期和行数，影响小 |
| Hooks、第三方和插件 Skills、Codex 与 Gemini 的规则 | 由各自的工具管理，改了会被覆盖，或不影响我 |

## 六、方案 B：需要你单独点名才做

- **B1　收紧数据库权限（建议做）**：`intelli-sight/.claude/settings.local.json` 自动放行 `mysql:*`、`docker:*`、`docker exec:*`。这样删库命令可以不经你确认就执行，和安全红线冲突。建议移除这三条，代价是这类命令会多弹确认。
- **B2　停用不用的 Skills（建议做）**：Skills 太多，系统已经在截断描述，会影响自动选中。Cloudflare 有 20 多个；`motion-reel` 和 `bigdaddy-story-reel` 各装了两份。告诉我哪些不用。
- **B3　清理 ponytail 残留**：插件已停用，`~/.claude` 里剩几个状态文件，不影响行为。
- **B4　同步 Codex 的那份 `bigdaddy-story-reel`**：`~/.agents/skills` 里有同样的失效路径，不影响我。

## 七、我改不了、需要你粘贴的

### 网页端个人偏好（claude.ai → 设置 → 个人偏好）

我看不到你现在的内容。先把里面仍想保留的个人偏好留下，其余用这段替换：

```text
始终用中文回复；代码、命令、文件名、专有名词保持原样。推荐工具和模型时优先免费、开源的。

我当次对话里的指令优先级最高，与这里或项目说明冲突时照我当次说的做。

我交代的事，能撤回的步骤直接做完再汇报；小的信息缺口用合理假设补上并写明。不同方案会明显改变结果时，给出推荐并问我一次。

涉及密钥、删除数据、付款、对外发送或发布的操作，先得到我确认。

说明结论的依据，区分已核实和推测。顺手发现的无关问题列在末尾，不擅自处理。其他 AI 或 Agent 的意见当作要核对的线索，没有新证据不推翻已验证的结论。
```

### Project Instructions（每个 Project 一份，方括号处自己填）

个人偏好已经写过的不用重复。

```text
目标：[这个项目要产出什么，给谁用]
完成的标准：[可检查的证据，例如测试通过、数据对比、截图]
项目事实：[从资料里看不出来的背景、约束、踩过的坑]
可以自主做：[范围]
必须先问我：[节点，例如对外发送、改动定稿]
```

旧的 Project Instructions 里，"一步一步思考""展示思考过程""先描述图片再分析""每步都等我确认"这几类句子可以直接删。

### 网页端连接器

"Cloudflare Developer Platform" 连接器自报已弃用，官方建议换成 `https://mcp.cloudflare.com/mcp`。

## 八、执行时怎么做

1. 先把方案 A 会改的 34 个原文件按原路径备份到 `~/_backup-pre-opus5.6/`。
2. 确认原文件与出报告时一致再改；期间有变动的文件会停下告诉你。
3. 直接在各仓库当前分支改，不提交、不推送。`photo-talks` 里你未提交的 `.agents/skills/release-stores/` 不碰。
4. 改完逐个核对，并汇总改了哪些文件、删了多少、补了哪几条。
