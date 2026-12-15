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
- Action 失败：确认动作键已在服务端 Page Action Registry 登记、已写入 manifest `pageActions`，并声明了 `action.request`（完整名带 `andx.` 前缀）。

## 部署失败

- `工程尚未绑定 AndX 目标` / `缺少安全导入的凭证引用`：先完成安全导入，再用 `andx.page.workspace.bind` 绑定当前工程（`project_id` + `exhibit_id`）；普通流程不配置 Profile 或环境变量，旧版管理 Profile 仅用于兼容既有管理 API。
- 401/403：检查项目级部署身份与授权范围，不要使用明文 Token 参数。
- 409：相同 page key/version 已存在，核对 SHA；禁止覆盖不可变版本。
- 健康检查失败：检查静态版本 URL、Content-Type、Nginx 和 MinIO。
