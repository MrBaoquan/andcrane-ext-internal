# 常见问题

## 打包失败

- `index.html` 不在 source root：MyriadBox 以 `exhibit.web.build` 回执返回的静态目录为准（不要猜 `web/wwwroot` 层级），并确认根目录有 `index.html`。
- 根绝对资源：把 `/assets/...` 改为 `./assets/...`。
- 内联脚本或事件：改为外部脚本和 `addEventListener`。
- 引用了 MyriadBox SDK：AndX 定制页只能使用 `@mrbaoquan/andx`。
- 文件过大或数量超限：检查媒体、sourcemap、node_modules 和构建残留。

## Bridge 测试失败

- 握手超时：检查 sandbox、parentOrigin 和协议版本。
- 能力缺失：required/optional 声明与宿主授权不一致。
- 状态读取失败：宿主未授权 `status.read`（完整名带 `andx.` 前缀）。
- 支付失败：检查宿主支付上下文、金额一致性和最终态查询。
- 撤销未触发：宿主生命周期事件或测试夹具时序问题。
- 找不到 SDK（`@mrbaoquan/andx`）：在工程安装真实 SDK（当前从 AndX 的 npm 源安装），或通过 `sdk_root` 指定包目录。
- Action 失败：确认动作键是**在服通用** Page Action Registry 已登记的动作，已写入 manifest `pageActions`，并声明了 `action.request`（完整名带 `andx.` 前缀）。**不要为单个展项在底座新增专属 Action/表/路由**；业务动作改用展项侧服务或底座既有通用能力（如 `receive-upload`），见 [base-boundary.md](base-boundary.md)。
- `andx.page.test.run` 等待超时：注入夹具依赖页面里的 `#status` / `#detail` 节点，业务页面不匹配时超时属工具限制，记录原因并用自有真实浏览器测试替代，不要标记为通过。
- sandbox 内 ES module / 资源被 CORS 拦截：sandbox iframe 是 opaque origin，静态资源需带 `Access-Control-Allow-Origin: *`（线上 `/interaction-pages/` 已由 Nginx 添加）；本地宿主 `serve.mjs` 只在临时副本注入 CORS 并改 `parentOrigin`，不要改生产 `wwwroot/config.js`。

## 部署失败

- `工程尚未绑定 AndX 目标` / `缺少安全导入的凭证引用`：先完成安全导入，再用 `andx.page.workspace.bind` 绑定当前工程（`project_id` + `exhibit_id`）；普通流程不配置 Profile 或环境变量，旧版管理 Profile 仅用于兼容既有管理 API。
- 401/403：检查项目级部署身份与授权范围，不要使用明文 Token 参数；开发者还需要项目/展项 `publish` 授权（授权补发后重新读取目录/上下文确认）。
- 400 `pageKey`/manifest 不一致：开发者 API 上传时 `pageKey` 必须为 `exhibit-{exhibitId}`；manifest 的 `version`、`displayMode`、`pageActions` 必须与上传参数、页面一致。
- 409：相同 page key/version 已存在，核对 SHA；禁止覆盖不可变版本。
- 健康检查失败：检查静态版本 URL、Content-Type、Nginx 和 MinIO。
- 隔离预览里提交失败 `ACTION_NOT_ALLOWED`：隔离预览按设计停用真实动作，不是页面或服务端故障；验收改用真实微信会话或展项自有服务的真实端到端测试。
- 桌面打开 `/x/{publicCode}` 显示“请在微信中打开”：`/x/` 走微信 OAuth，属正常拦截；真机双入口验收需微信环境。
- 预览 URL 的 token：只从命令行传入脚本，不写入报告、日志、README 或工作区。

## 底座边界与回滚

- 发现有人往 AndX 底座加了展项专属 Action / 表 / 路由（例如 2026-12-17 的 `welcome.*`、`welcome_avatar_task`、`/api/edge/welcome-avatar/*`）：按 [base-boundary.md](base-boundary.md) 回滚——备份数据库 → `migrate.js revert` 回退专属迁移并删表 → `docker tag` 恢复旧镜像为 `andx-api:latest` → rollback compose `up -d --no-deps --no-build api` → 等 healthy + `/api/health` 200 → 删除自定义镜像 tag 与 bundle → 验证专属路由 404 → 本地 checkout/删除定制文件并重跑 typecheck/测试/build → 旧证据标注“已回滚”，新方案单列证据。
- 错误做法信号：`ACTION_DEFINITIONS` 里出现具体展项命名的 `actionKey`；新增的表/字段直接对应某个展项的业务字段（头像尺寸、展示秒数等）；控制器路由带展项业务名；为了页面能调用而注入 `WelcomeAvatarService` 之类专属 provider。出现这些应立即停下改方案。
- 正确替代：先看既有通用能力（`receive-upload` 反向上传、通用 `starlight.*`、AIP 等）；覆盖不了就在展项侧自建服务与页面（参考 `欢迎屏/service/`），展项机对接展项服务并用工程外配置注入独立密钥。
- 迁移/发布通用注意：旧镜像 `dist/` 可能没有 `migrate.js`（需要把通用迁移入口编进新 dist）；compose 覆盖用 `--profile full run --rm --no-deps --entrypoint node api dist/migrate.js run`；SSH 传 bash 脚本需无 BOM + LF，否则报 `﻿: command not found`；MySQL 字符串用单引号、join 列加表别名；生产冒烟数据（Redis `andx:interaction:web-session:<sha256(token)>`、测试表行、临时脚本）必须清理。
- 测试偶发 `Hook timed out in 10000ms`：并发/首轮 transform 慢导致，重跑全套确认与本次改动无关后再继续。

## 展项自建业务服务

- 手机页打不开 / 循环“正在连接”：检查展项服务进程与端口、`baseUrl`、HTTPS 证书；页面与 API 必须同源（Cookie 会话 `HttpOnly; SameSite=Lax`，反代需转发 `X-Forwarded-Proto: https` 才会带 `Secure`）。
- 大屏客户端一直离线：检查心跳请求头 `x-screen-key` 是否与 `WELCOME_SCREEN_KEY` 一致、时间/网络是否可达；查看服务端 401。
- 手机一直排队不展示：确认大屏客户端已配置 `baseUrl`/`screenKey`/`qrImage` 且心跳在线、轮询 claim 正常；排队 10 分钟会过期并清理照片。
- 展示后手机没变化：大屏需在展示结束后调用 complete；客户端网络错误有限重试，400/404/409 表示任务已撤回/过期/终态，应停止重试并继续轮询。
- 照片/隐私：照片只存活跃任务临时文件（`data/photos/`），完成/撤回/过期立即删除；`state.json` 不能包含照片 base64；`data/` 不提交、不打包进证据。
- 证据：本地 mock/本地服务联调、模拟头像截图、公网部署、微信真机必须分层记录；未部署/未真机验证的项目如实列为待办，不能写成线上通过。
