# Interaction Bridge v1 开发边界

- 协议版本固定为 `1.0`（协议 ID `andx-interaction-bridge/1.0`）。
- 定制页通过 `@mrbaoquan/andx` 的 `createCustomPageBridge` 接入，不手写不可控的 `postMessage`。
- iframe 必须使用 `sandbox="allow-scripts"`，不能增加 `allow-same-origin`。
- 页面只接收宿主授权的能力。完整能力名 = `andx.` 前缀 + 下列名称（代码中优先用 SDK 导出的 `BridgeCapabilities` 常量，不要手写字符串）：
  - `session.read`
  - `status.read`
  - `payment.request`
  - `payment.events`
  - `lifecycle.events`
  - `visibility.events`
  - `action.request`
- 页面不能直接访问 AndX API、Cookie、CSRF、OpenID、支付签名或设备协议。
- 支付金额以 ready 上下文和服务端会话为准；页面不得传入金额覆盖。
- 状态必须映射到 `IDLE / STARTING / PLAYING / OFFLINE / ERROR`，并处理 `SESSION_EXPIRED` 和 `bridge.revoked`。
- 用户取消支付后恢复可操作状态；支付成功后等待宿主最终态，不以客户端回调代替服务端订单状态。
- `action.request` 只允许调用服务端 Page Action Registry 已登记、且写进当前版本 manifest `pageActions` 的动作（页面用 `bridge.requestAction(actionKey, args, { idempotencyKey })`）。它不是通用 API 代理，不接受 URL、方法或请求头；设备生命周期命令（`start` / `stop` / `safety.stop`）不得走 Action。
- 照片等较大文件按协议约定的分块 Action 上传，禁止把大段 Base64 塞进单条 Bridge 消息（单条消息上限 65,536 字节）。小头像可在客户端压到 288px JPEG，并同时受服务端限制（例如 base64 ≤ 50,000 字符、解码 ≤ 40 KiB）。
- 上表动作键需在**在服**服务端 `ACTION_DEFINITIONS` 登记；不得为单个展项向底座新增专属动作、表或设备路由。业务能力由展项侧服务承载，通用能力选择与边界见 [base-boundary.md](base-boundary.md)。
