---
name: andx-custom-page-development
description: 开发、测试和交付 AndX Interaction Bridge 定制页；支持任意静态 H5、MyriadBox Web 产物、预览部署和二维码验收，并遵循 AndX 底座通用边界（业务归展项侧）。
---

# AndX 定制页开发助手

## 目标

把已确认的展项需求实现为可部署的 AndX 定制页静态 H5，并完成 Bridge 契约测试、打包、预览部署、人工验收、激活和二维码证据闭环。

AndX 定制页运行在宿主页面的 sandbox iframe 中，只使用 `@mrbaoquan/andx` 的 `createCustomPageBridge`。它不直接访问 AndX API、Cookie、OpenID、支付签名、设备命令或 MyriadBox `/providers`。**AndX 底座只提供通用能力，业务能力由展项自己决策与承载**：不要把某个展项的排队/限额/展示时长/回执等业务写成专属 Action、专属表或专属设备路由塞进底座；具体边界与决策顺序见 [base-boundary.md](references/base-boundary.md)。

**需要独立后端 / 长驻队列 / 文件算法处理 / 自有手机 H5 或独立入口时，不要硬塞进定制页或改底座业务代码，改用底座统一托管的开发者自定义服务（svc）**：开发者只通过开发者 API 注册服务、配置受管密钥、登记不可变镜像版本并精确确认镜像 ID 激活；底座负责隔离容器、数据卷、受管密钥注入与受管 nginx 路由 `/svc/{serviceKey}/`。**开发者不接触 nginx / compose / 宿主机端口 / 共享网络**（旧手工改 nginx 的做法已废弃）。完整流程与与定制页的关系见 [base-boundary.md](references/base-boundary.md)。

必需的 `com.himind.andx-custom-page-tools` 未安装或 Capability 不可用时，停止自动执行并提示安装插件；可以继续做只读需求分析和方案设计，但不得声称已完成测试或部署。

## 开发接入（无需手工配置）

1. 管理员在 AndX 后台创建开发者、授予项目（含未来展项）或指定展项的开发/发布权限，复制个人开发接入 JSON。
2. 用户将接入 JSON 粘贴到支持安全导入的 HiMind 展项对话；本机通用安全导入通道在持久化前移除秘密，AndX 扩展验证远程身份及业务权限，宿主加密保管。AI 只收到 `credential_ref`。不要要求用户填写 Profile、环境变量或凭证中心。
3. 使用 `andx.page.access.directory` 列授权项目；指定 AndX 项目编号后列展项。多选时只问一次目标，不从工作台 pid 推断。
4. 使用 `andx.page.workspace.bind` 绑定当前工程；确认真实会话工程及页面根目录，唯一授权目标可直接调用绑定；已有绑定不能静默覆盖。同仓多页面分别绑定各页面根目录，不能使用全局当前展项。每次交付用 `andx.page.workspace.resolve` 读取快照。
5. 新建展项使用 `andx.page.exhibit.create`（需独立创建权限），不需要预先注册设备；发布页面也不依赖在线设备。
6. 外部 AI 客户端若不能在持久化之前拦截，不能保证其自身历史不留密钥。通过 HiMind 安全导入后把无密钥引用交给外部客户端；宿主管控的网关会拒绝声明可识别的残留凭证，不能保证识别任意秘密或编码。
7. 现场设备另用 `andx.page.device.enrollment` 或后台“接入一台设备”签发一次性码，可信宿主换取并保存自己的设备密钥。不能把开发密钥放进设备或网页。

## 先选构建提供方

### MyriadBox 工程

1. 使用已安装的 `com.himind.exhibit-development-tools`。
2. 调用 `exhibit.web.build`，参数为 `target: "web"`。
3. 以构建回执实际返回的静态目录作为 `source_root`，检查其根下有 `index.html`；不猜 `wwwroot` 层级。
4. 不要把 MyriadBox 的 `dist`、APK、`myriadbox.runtime.json`、`sdk/myriadbox.js` 或 Provider 放进 AndX 包。
5. 页面业务代码不得依赖 `window.MyriadBox` 或 `/providers/`。

### 任意框架或已有静态产物

1. 使用项目现有构建方式产出 `dist/`。
2. 确认根目录包含 `index.html`，资源使用相对路径。
3. 媒体、字体和其他资源必须位于 `dist/` 内并被静态打包。
4. 不额外创建第二套 Vite/Webpack 构建器；本技能只消费构建产物。

完整边界见 [build-provider.md](references/build-provider.md)。

## 必须确认的输入

- 工程绑定解析出的 AndX `project_id` 与 `exhibit_id`（开发者交付两者都必填，不能从展示编号或工作台 pid 推断）。
- `page_key`：开发者交付固定为 `exhibit-{exhibit_id}`（由绑定提供）；只有显式走旧版管理 Profile 时才允许自定义 2-64 位小写字母、数字或连字符。
- `version`：每次构建不可复用。
- `display_mode`：`embedded` 或 `immersive`。
- 最小 Bridge 能力：`required_capabilities` 和 `optional_capabilities`。
- 构建来源、静态目录、目标分辨率、业务状态和验收标准。

Bridge 能力、握手和安全边界见 [bridge-contract.md](references/bridge-contract.md)。

## 开发规则

1. 只使用 Interaction Bridge v1，不修改协议版本和消息名称。
2. 支付请求必须通过宿主代理；页面不得持有金额覆盖、商户号、OpenID 或签名参数。
3. 状态映射统一使用 `IDLE / STARTING / PLAYING / OFFLINE / ERROR`。
4. 首屏必须不依赖大视频加载；媒体优先提供海报和失败兜底。
5. 所有资源使用相对路径；禁止 `<base>`、meta refresh、内联脚本和内联事件。
6. 页面不得直接请求 AndX API；禁止引用 `/providers/`、`window.MyriadBox` 或 `myriadbox.runtime.json`。
7. 移动端至少检查 390×844、430×932 和安全区；`immersive` 模式必须验证全屏铺满。
8. 文案应说明当前状态、失败原因和可执行的下一步，不使用空泛口号。
9. 内容提交、上传等受控动作只能使用 AndX 服务端 Page Action Registry 在服版本已登记的**通用**动作键（以当前在服代码的 `ACTION_DEFINITIONS` 为准，如既有的 `starlight.*`）：在 manifest 的 `page_actions` 声明白名单、在 Bridge 能力里声明 `action.request`（完整名带 `andx.` 前缀），页面通过 SDK 的 `bridge.requestAction(actionKey, args, { idempotencyKey })` 调用。不得自造动作键，也不能借 Action 访问任意 API；未登记的动作即使打包成功也会在运行时被拒绝，设备生命周期命令不走 Action。
10. 页面需要新的业务动作（排队、限额、展示时长、回执、撤回等）时，**不要往 AndX 底座新增展项专属动作/表/路由**：先看底座已有通用能力能否覆盖（例如只需把图片传给展项机可用 `receive-upload` 反向上传）；覆盖不了就在展项侧自建业务服务与自有手机页，展项机对接展项服务。只有确认是跨展项通用能力时才可修改底座并单独评审。详见 [base-boundary.md](references/base-boundary.md)。
11. **基础设施不归开发者**：不得手写或修改 AndX 的 nginx 配置、compose、宿主机端口或共享网络（如 `andx_default`）。展项自有服务需要独立入口时，按底座 `custom-service` 规则托管：开发者 API 注册 `serviceKey` → 设置受管密钥 → 登记不可变镜像版本（记录精确 `imageId`）→ 提交 `expectedImageId` 激活/回滚/停止；底座生成 `/svc/{serviceKey}/` 路由、`nginx -t` + `reload`、注入密钥、创建隔离容器与命名卷，并用 `proxy_cookie_path` 收敛 Cookie 作用域到 `/svc/{serviceKey}/`。服务内页面与 API 用相对路径、按自身根路径 `/` 提供；镜像需声明可写数据目录归属运行用户（如 `RUN mkdir -p /data && chown node:node /data`）。

## 底座通用边界（重要）

- **底座通用**：Interaction Bridge、会话/身份、定制页托管与部署、已登记的通用 Page Action、`receive-upload` 反向上传、设备 HMAC/心跳、AIP/媒体、**自定义服务（svc）托管（`custom-service`：注册、受管密钥、不可变镜像版本、精确激活/回滚/停止、隔离容器、受管 nginx `/svc/{serviceKey}/`）**等。
- **业务归展项**：排队规则、限额、展示时长、状态机、回执/撤回、照片生命周期、业务文案与页面由展项自建服务/展项机/展项页面承载（参考案例 `欢迎屏/service/`：作为 `serviceKey=welcome` 的普通租户由底座托管在 `https://andx.andcrane.com/svc/welcome/`，手机页同源 HTTP + `x-screen-key` 展项机接口，不依赖 AndX 定制代码，也不手写 nginx/compose）。
- **禁止**为单个展项在 AndX core 增加专属 `ACTION_DEFINITIONS` 分支、实体/迁移、控制器或服务注入；定制页受宿主能力限制不是往底座塞业务的理由。
- **教训**：2026-12-17 曾把欢迎屏 `welcome.*` 动作、`welcome_avatar_task` 表与 `/api/edge/welcome-avatar/*` 写进底座并上线，随后按决策 A 全部回滚；之后展项服务上线时又手工改了 AndX 容器 nginx（`/welcome/` 反代）并手写 compose 接入 `andx_default`，2026-12-21 按“底座统一管理规则”整改为通用 `custom-service` 托管并撤除手工配置（旧 `/welcome/` 404）。完整回滚/整改步骤、svc 开发者流程与“确需通用能力”发布注意见 [base-boundary.md](references/base-boundary.md)。

## 线上接入要点（实测踩坑）

1. **pageKey 固定规则**：开发者 API 上传路径为 `/api/developer/projects/{projectId}/exhibits/{exhibitId}/pages` 时，`pageKey` 必须为 `exhibit-{exhibitId}`；manifest 中 `version`、`display_mode`、`page_actions` 必须与上传参数/页面一致。上传前核对线上已有版本的 SHA-256，同一版本不同 SHA 直接阻断。
2. **CORS 与 opaque origin**：sandbox iframe（`allow-scripts` 无 `allow-same-origin`）为 opaque origin，ES module 与静态资源请求按 CORS 处理。线上 `/interaction-pages/...` 由 Nginx 附带 `Access-Control-Allow-Origin: *`；本地宿主模拟器应复制 `wwwroot` 到临时目录后注入 CORS 并改副本的 `parentOrigin`，**不要修改生产 `wwwroot` 里的 `parentOrigin`，其值从目标环境配置读取**。
3. **隔离预览不等于业务通过**：官方隔离预览授予 Bridge 能力，但 `requestAction` 固定返回 `ACTION_NOT_ALLOWED`（防止预览产生真实副作用）；页面应展示明确失败提示并停留原页。业务验收必须用真实微信会话或展项自有服务的真实端到端测试；如果页面依赖的自定义业务动作需要往底座加专属代码，停下来按 [base-boundary.md](references/base-boundary.md) 改用通用能力或展项侧服务。
4. **`/x/{publicCode}` 仅微信内可用**：桌面浏览器打开会显示“请在微信中打开”（并产生一次未走微信 OAuth 的 401 响应），这是设计行为；固定二维码编码 `/x/{publicCode}`，不要编码静态版本 URL。
5. **凭证安全**：官方工具流程要求通过 `himind.credential-import.v1` 安全导入开发者接入 JSON，Agent 只持有 `credential_ref`。若当前会话无法完成安全导入，只有在用户明确提供凭证并授权后才可直接使用 AndX 开发者 API；凭证仅存本机私有目录，不进入工作区、日志、候选包或证据，生产激活必须由用户确认精确版本与 SHA。
6. **svc 入口与旧手工入口**：底座托管服务的固定入口是 `https://<域名>/svc/{serviceKey}/`（`/svc/{serviceKey}` 301 补斜杠）；上线验收检查页面/资产/健康检查 200、Cookie `Path=/svc/{serviceKey}/`、旧手工路径（如 `/welcome/`）已 404。开发者 API 路径为 `/api/developer/projects/{projectId}/services`，激活必须提交精确 `expectedImageId`，回滚提交最新 `expectedActivationId`；不得直接改底座 nginx/compose。
7. **测试工具边界**：`andx.page.test.run` 的注入夹具依赖页面 `#status` / `#detail` 节点，业务页面可能等待超时；把它记录为工具限制，不伪造通过，改用自有真实 Edge/Playwright 流程测试 + 生产冒烟。

## 测试与验真

1. `andx.page.project.inspect`：检查静态目录、入口、文件类型、大小和 MyriadBox 运行时边界。
2. `andx.page.contract.validate`：检查 page key、版本、展示模式和 Bridge 能力。
3. `andx.page.test.run`：使用真实 `@mrbaoquan/andx` SDK 运行 sandbox iframe Bridge 夹具。它依赖注入夹具的 `#status/#detail` 节点，业务页面可能超时；超时不算通过，也不代表页面错误，需用自有真实浏览器测试覆盖 UI 流程并在交付说明中注明。
4. 可选使用 `exhibit.web.experience.inspect` 检查文案、动态、`prefers-reduced-motion` 和转场规则。
5. 在真实 `/x/{publicCode}` 入口完成 Console、Network、截图和微信双入口验收（桌面只能验证“请在微信中打开”的拦截提示，真机需微信环境）。
6. `andx.page.test.run` 需要工程已安装真实 SDK（当前从 AndX 的 npm 源安装：`npm install @mrbaoquan/andx --registry http://upm.andcrane.com:4873`），也可把包目录传给 `sdk_root`。夹具对 Action 只模拟宿主，不证明服务端已登记动作、页面真实流程或现场可用。
7. 涉及真实 Action 的页面：本地自测 → 线上隔离预览（只验证加载/握手/本地处理/失败提示）→ 服务端动作已部署 → 生产 API 冒烟（临时会话，事后清理）→ 微信真机；每层结果分开记录，不互相替代。

`andx.page.test.run` 证明协议和 SDK 契约，不替代页面业务 UI、真实支付、微信环境或现场体验验收。

## 打包与预览

1. `andx.page.package` 生成不可变 ZIP、`manifest.json` 和 SHA-256；动作白名单通过 `page_actions` 写入 manifest。
2. `andx.page.deploy.preview` 根据工程绑定，通过短期调用 Broker 使用个人开发凭证上传候选；不传原始密钥。
3. 读取回执的 `preview.previewUrl` 打开真实 Bridge 隔离预览，支付、内容提交和现场动作停用（`requestAction` 固定返回 `ACTION_NOT_ALLOWED`）。此时 `/x/` 仍为现有线上版本。预览 URL 含临时 token，只从命令行传入，不写入报告或工作区。
4. 上传前必须核对现有版本的 SHA-256；相同版本但 SHA 不同直接阻断。
5. 健康检查失败时不得进入人工生产审批。

部署参数和安全规则见 [delivery-gates.md](references/delivery-gates.md)。

## 生产激活与二维码

1. 预览上传、Bridge 契约测试和隔离候选页面验收通过后，才进入生产审批。
2. 激活必须由人工明确批准，并提交预览回执中的部署编号、SHA-256 和 `expected_activation_id`。出现并发版本变化时停止，不刷新修订后静默重试。
3. 现场二维码固定编码 `/x/{publicCode}`，不得编码静态版本 URL。
4. 激活后验证当前生效版本、静态资源、宿主入口和二维码，并保留回执。
5. 回滚只按 AndX 精确激活历史执行，不猜测目标版本。

## 失败处理

先按 [troubleshooting.md](references/troubleshooting.md) 分类，不要反复重试同一动作：

- 静态资源 404：检查相对路径和包根目录。
- Bridge 握手失败：检查 sandbox、`parentOrigin`、frame source 和协议版本。
- 能力缺失：检查 required/optional 声明和宿主授权。
- 支付无结果：等待宿主最终态，不以客户端回调代替服务端状态。
- 上传冲突：核对 page key、version 和 SHA，不覆盖不可变版本。
- 健康检查失败：查看部署 URL、Content-Type 和 Nginx/MinIO 链路。
- Action 运行时被拒：确认动作已在**在服**服务端登记并部署、已写入 manifest `pageActions`；隔离预览中的 `ACTION_NOT_ALLOWED` 是预期行为。
- 设备接口 401/409：核对签名原文（含 `/api` 前缀、空 body 摘要）、毫秒时间戳与 nonce 唯一性；409 多为任务已终态/撤回或重复完成，按状态机处理而不是盲目重试。

## 完成标准

- 静态契约、Bridge 测试、打包和预览健康检查全部通过；未能运行的官方工具项如实标注原因，不伪造通过。
- 真实 `/x/` 页面证据包含截图、Console、Network、制品 SHA 和当前版本。
- 人工确认微信双入口与二维码。
- 生产激活有审批、精确回执和可回滚目标。
- 页面只使用在服通用动作或底座已有通用能力；涉及排队/回执/撤回等业务能力时已在展项侧实现并完成真实浏览器/真实客户端联调，未为单个展项修改 AndX 底座（或确有通用能力改动并完成评审、发布、回滚准备与数据清理）。
- 需要独立入口/后端时已按底座 `custom-service` 规则托管（`/svc/{serviceKey}/` 验收通过），未手写或修改 nginx/compose/共享网络。
设备接入码是 bearer 凭证。设备接入能力只向普通工具结果返回私有交接路径；不要读文件并粘贴到对话，交由可信设备部署流程消费，使用后清理。工作流默认 preview_ready 出口，生产需明确选择发布出口。

## 当前接入版本

本流程最低 HiMind Agent 0.3.94、AndX 定制页工具 0.2.1（含 `storage: managed-v1` 声明；0.2.0 在要求该声明的 Agent 上无法加载）。授权展项目录按 `nextCursor` 继续查询，向目录能力传入 `after_id`，不要把第一页当作全部展项。原生 AI 页面在粘贴阶段本机导入，随后按当前任务工程明确绑定；不使用共享全局展项。

后台复制的完整 JSON 应保留 `importProtocol: "himind.credential-import.v1"` 和 `extensionId`。工作台仅识别这个通用信封；普通云端聊天不调用本机导入、不新增 Agent 在线依赖。信封导入遇离线、扩展缺失、授权或验证失败时不保存、不发送原文，只显示通用错误；成功仅持久化脱敏回执。本机 Agent 保管秘密，AndX 扩展解释业务，工作台服务端只拒收未处理信封。任意自由文本密钥、未支持编码/附件、外部客户端历史和直连 Runtime 不在完整保护承诺内。

MyriadBox 构建的已知启动包装由检查工具写入独立内容寻址适配目录，原始构建不变；仅移除平台生成的启动包装。业务仍依赖宿主、父目录资源或未知内联脚本时拒绝交付，需要显式移植。SDK 默认从工程及父级 node_modules 查找。Workflow 统一开发入口，构建来源只选一次，默认止于预览；发布说明有默认值。

0.5.0 更新：新增**底座统一托管的开发者自定义服务（svc）**规则与 `custom-service` 开发者流程（`/svc/{serviceKey}/`、受管密钥/不可变镜像版本/精确激活回滚、隔离容器与命名卷、`proxy_cookie_path` 收敛 Cookie 作用域）；明确**开发者不碰 nginx/compose/宿主机端口/共享网络**，基础设施由底座统一管理。记录 2026-12-21 欢迎屏从手工 `/welcome/` 反代迁移到 `/svc/welcome/`（旧入口 404，线上端到端 22/22）。保留：自定义 H5 与 svc 并列关系、底座通用边界、dev API `pageKey=exhibit-{id}`、sandbox opaque origin 的 CORS 要求、隔离预览停用 Action、`/x/` 仅微信、`andx.page.test.run` 夹具限制。workflow 的 `min_version: 0.2.0` 兼容 0.5.0。

0.4.0 更正：0.3.0 中“把新业务 Action、实体/迁移、设备领取回执接口加到 AndX 底座”的指引已废弃并删除（`server-page-actions.md` 已移除），改为 [base-boundary.md](references/base-boundary.md)：底座只做通用能力，业务由展项侧自建服务承载；附 2026-12-17 欢迎屏底座回滚记录、`receive-upload` 等通用能力用法与展项服务验收顺序。另保留：dev API `pageKey=exhibit-{id}`、sandbox opaque origin 的 CORS 要求、隔离预览停用 Action、`/x/` 仅微信、`andx.page.test.run` 夹具限制。workflow 的 `min_version: 0.2.0` 兼容 0.4.0。

确定性工具自动登记候选/Bridge/部署/证据回执；规格与候选验收报告经 andx.page.receipt.save 登记，发布回执只能来自真实 API。
