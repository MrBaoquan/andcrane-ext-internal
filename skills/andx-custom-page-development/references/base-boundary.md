# 底座通用边界与展项业务承载

## 原则

- **AndX 底座只提供通用能力**：Interaction Bridge、会话/身份、定制页托管与部署、已登记的通用 Page Action、`receive-upload` 反向上传、设备 HMAC/心跳、AIP、媒体、通知等。通用能力不包含任何具体展项的名称、字段、文案、时长或业务状态机。
- **业务能力由展项自己决策与承载**：排队规则、限额、展示时长、回执/撤回、审核、照片生命周期、业务文案与状态机属于展项业务，应放在展项自己的服务、展项机或展项自有页面中，不得写成 `welcome.*` 这类展项专属 Action、专属表或专属设备路由塞进 AndX core。
- **禁止为单个展项修改底座**：不得在 AndX 服务端新增展项专属的 `ACTION_DEFINITIONS` 分支、实体/迁移、控制器或硬编码服务注入；定制页受限于宿主的约束不是往底座加业务的理由。
- **基础设施归底座**：开发者不得手写/修改 AndX 的 nginx、compose、宿主机端口或共享网络（`andx_default`）。需要独立入口时使用底座统一托管的**开发者自定义服务（svc）**，由底座分配 `/svc/{serviceKey}/` 并管理反代、Cookie 作用域、密钥注入与容器生命周期。

## 自定义 H5 与 svc 的关系

两者是底座统一管理的**并列**开发者交付物，不是包含或替代关系：

| 维度 | 自定义 H5（custom page） | svc（developer custom service） |
| --- | --- | --- |
| 本质 | 静态资源包（ZIP：HTML/CSS/JS/媒体） | 容器化服务（镜像 + 启动配置，可自带 H5/API/队列） |
| 运行位置 | 对象存储，宿主 `/x/{publicCode}` 页面 sandbox iframe 加载 | 底座 runtime 创建的独立容器（非 root、只读 rootfs、独立网络、限额） |
| 入口 | `/x/{publicCode}` → 微信 OAuth → 宿主页 → iframe | `https://<域名>/svc/{serviceKey}/`（底座生成路由，可配二维码） |
| 通信 | 只能通过 `@mrbaoquan/andx` Bridge + 已登记通用 Page Action | 服务自有 HTTP/H5，同源访问，不依赖 AndX 宿主或 Bridge |
| 身份/会话 | 宿主注入的微信交互会话 | 服务自管 Cookie（底座 `proxy_cookie_path` 收敛到 `/svc/{serviceKey}/`） |
| 密钥/存储 | 无服务端密钥/存储 | 受管密钥（AES-256-GCM 入库，manifest 只声明名称）+ 受管命名卷 |
| 业务逻辑 | 受限于底座已登记通用动作，不能加展项专属动作 | 完全由开发者决定（队列、限额、状态机、人脸处理、数据库等），底座不感知业务 |
| 发布 | ZIP → 候选 → 隔离预览 → 精确 SHA 审批 → 激活/回滚 | 登记服务 → 受管密钥 → 不可变镜像版本（记录精确 `imageId`）→ 精确 `expectedImageId` 激活/回滚/停止 |
| 适合 | 轻量互动、表单、抽奖、调用已有通用动作、依赖 AndX 会话/宿主 | 需要独立后端、长驻任务队列、文件/算法处理、自有手机 H5 或独立入口 |

要点：自定义 H5 的 sandbox CSP `connect-src 'none'`，不能直接调 svc（除非底座以后新增通用代理）；svc 不需要也不应该用 AndX 宿主 iframe 或 Bridge。

## 底座托管 svc 的开发者流程（通用 `custom-service` 模块）

开发者只通过开发者 API 声明，**不碰 nginx/compose/宿主机端口**：

1. `POST /api/developer/projects/{projectId}/services` 注册 `{ serviceKey, name, exhibitId? }`；`serviceKey` 2–31 位小写字母/数字/连字符、以字母开头、全局唯一；底座返回 `entryPath=/svc/{serviceKey}/`、`entryUrl`。
2. `PUT /api/developer/projects/{projectId}/services/{serviceId}/secrets` 写入受管密钥（`{ name, value }`，大写环境变量名）；值加密入库，接口只返回名称。
3. `POST …/services/{serviceId}/deployments` 登记不可变版本：`{ version, image, port, healthPath, env?, secrets?, volumeMountPath?, readOnlyRootfs?, user?, memoryMb?, cpus? }`；底座校验镜像存在并记录精确 `imageId`（`sha256:…`），校验所需密钥名已配置。镜像内要声明可写数据目录并归属运行用户（如 `RUN mkdir -p /data && chown node:node /data`），受管命名卷首次挂载才能继承属主。
4. `POST …/services/{serviceId}/deployments/{deploymentId}/activate` 提交 `{ expectedImageId, reason }`（必须与版本记录的精确 `imageId` 一致，底座还会再次核对标签未漂移）；底座蓝绿启动隔离容器（`andx-svc-{serviceKey}-next` 健康检查通过后替换旧容器）、写入受管 nginx 路由并 `nginx -t` + `reload`。
5. 回滚 `POST …/rollback { expectedActivationId, reason }`（按最新激活历史精确回滚）；停止 `POST …/stop { reason? }`；历史 `GET …/activations`。
6. 服务内部按自身根路径提供页面/API（如 `/`、`/assets/*`、`/api/*`），页面用相对路径；Cookie 按 `Path=/` 设置即可，底座受管路由 `proxy_cookie_path / /svc/{serviceKey}/;` 收敛作用域；健康检查路径相对于服务根。
7. 上线验收必须走 `/svc/{serviceKey}/`：`/svc/{serviceKey}` 301 → `/svc/{serviceKey}/`、页面/资产/健康检查 200、Cookie `Path=/svc/{serviceKey}/`、旧手工入口 404（若曾存在）；不自行拼域名或修改底座 nginx。

底座实现参考：`F:\WebProjects\AndX\server\src\modules\custom-service\`、迁移 `AddCustomServices1747000000048`、运维文档 `docs/ops/custom-services.md`。

## 定制页需要业务动作时的决策顺序

1. **先盘点底座已有通用能力**（以在服版本源码/文档为准）：
   - 已登记的通用动作（如 `starlight.*`）能否满足？
   - 只是“手机上传图片/视频给展项机”→ 用通用 `receive-upload` 反向上传：展项机用节点鉴权创建上传会话、展示二维码（使用服务端返回的 `uploadUrl`，保持当前环境域名，不拼接生产地址），手机在小程序/H5 上传，展项机轮询 `GET /api/edge/receive-upload-sessions/:sessionId` 并在 `COMPLETED` 后下载 `media.downloadUrl`；点取消用 `DELETE`。不涉及任何展项专属代码。
   - 需要展项机可控的通用排队/任务下发可评估 AIP/Edge 通用协议；不要临时造专属接口。
2. **通用能力覆盖不了业务（排队位置、展示时长、回执、撤回、状态页等）→ 在展项侧自建业务服务**：
   - 服务放在展项工作区内（如 `欢迎屏/service/`），零依赖或使用项目自己维护的依赖。
   - 手机页可复用展项页面资产，但直接同源调用展项服务 HTTP（Cookie 会话），不依赖 AndX 宿主或 Bridge；页面照片本地解码/压缩后再上传。
   - 展项机（Godot 等）与展项服务之间用独立密钥（环境变量/工程外配置注入），不读取 AndX 开发者密钥或节点密钥。
   - 照片按业务规则临时保存、终态立即删除；证据不含密钥/token/Cookie。
3. **只有确认是跨展项通用能力**（与具体展项字段/文案/时长无关）时，才可以修改 AndX 底座：先写通用能力设计与验收标准，再实现、测试、单独评审、发布与回滚；不得夹带某个展项的专属逻辑或命名。

## 教训案例：2026-12-17 欢迎屏底座回滚

- **错误做法**：为了让手机定制页调用 `welcome.avatar.submit` / `welcome.task.status` / `welcome.task.withdraw`，在 AndX 底座新增了 `welcome_avatar_task` 表（迁移 `AddWelcomeAvatarTask1747000000048`）、`WelcomeAvatarService`、`WelcomeAvatarEdgeController`（`/api/edge/welcome-avatar/*`）以及 `ACTION_DEFINITIONS` 分支并部署上线。这属于为单个项目定制底座，违背通用原则。
- **回滚处理（决策 A）**：
  1. 备份数据库（`mysqldump` + `gzip -t`）；
  2. 用带迁移入口的镜像执行 `node dist/migrate.js revert` 回退 `AddWelcomeAvatarTask1747000000048`（表被删除，migrations 表恢复上一版本）；
  3. `docker tag andx-api:rollback-... andx-api:latest` 恢复旧镜像，用 compose 覆盖只改 `api.image` 的 rollback 文件 `up -d --no-deps --no-build api`，轮询 healthy + `/api/health` 200；
  4. 删除自定义镜像 tag（`docker rmi andx-api:<custom>`）、删除 release 下的 bundle 与自定义 compose，保留 `ROLLED_BACK.md`、数据库备份与 rollback compose；
  5. 验证被撤下的设备路由返回 404；
  6. 本地 AndX 工作区 `git checkout` 还原三个交互文件、删除新增的 welcome 文件，重跑 `npm run typecheck`、相关 spec、`npm run build`，确认 `server/src` 与 `dist` 无定制残留；保留的只有既有通用改动。
- **业务迁移**：欢迎屏自建 `欢迎屏/service/`（展项头像服务：手机同源 Cookie API + 手机页 + 大屏 `x-screen-key` 心跳/领取/回执），Godot 客户端改为 `scripts/screen_task_client.gd`，二维码不再内置而由工程外配置 `qrImage` 注入。该服务先以独立容器部署在 KR_ECS，但当时手工改了 AndX 容器 nginx（`/welcome/` 反代）并手写 compose 接入共享网络 `andx_default`——这同样属于开发者越权动底座基础设施。2026-12-21 按“底座统一管理规则”整改：底座新增通用 `custom-service` 模块（服务注册/受管密钥/不可变镜像版本/精确激活回滚/隔离容器/受管 nginx `/svc/{serviceKey}/`，无任何欢迎屏专属逻辑），欢迎屏作为普通租户 `serviceKey=welcome` 迁到 `https://andx.andcrane.com/svc/welcome/`；手工容器与手工 nginx 配置全部撤除（旧 `/welcome/` 404，Cookie 作用域收敛 `Path=/svc/welcome/`），线上真实 HTTPS + 真实 Godot 主场景 + Edge 端到端 22/22 通过。业务归展项侧、基础设施归底座，都不需要为单个展项改通用底座业务代码。
- **记录要求**：被回滚的旧证据目录要加“已回滚/历史方案”标注，并新建证据目录记录新方案，避免后来者把历史冒烟当现行状态。

## 展项自建业务服务的验收顺序

1. 规则单测：假时钟 + 临时数据目录覆盖队列上限、会话隔离、幂等、过期、撤回、领取/重复领取、回执幂等、超时未回执、照片清空、历史清理。
2. HTTP 测试：Cookie 会话、鉴权失败、错误码、请求体限制、未知路由/方法、静态资源安全头。
3. 真实浏览器 E2E：390×844 与 430×932、选照片/裁切/同意/提交/排队/展示/完成/撤回/刷新恢复，0 Console 错误、0 失败请求。
4. 真实客户端联调：如 Godot 无头客户端对接服务，校验心跳、领取、JPEG 解码、展示时长、回执、照片清理。
5. 画面取证：5000×500 渲染，模拟头像必须标注“本地模拟”，不写成线上真实扫码。
6. 部署后：HTTPS 入口必须走底座统一路径 `/svc/{serviceKey}/`（301/200、资产、健康检查、Cookie `Path=/svc/{serviceKey}/`、旧手工入口 404；不自行改 nginx 或拼域名）、固定入口二维码（编码服务固定地址，不编码版本路径）、微信小程序 web-view 与微信浏览器双入口真机验收、现场长时间运行观察。
7. 证据与文档：结果分层记录，未完成项如实列为待办；密钥/Cookie/token/csrf 不进入工作区、日志、截图或报告。

## 确需修改底座时（仅限通用能力）

- 发布：本地 `server/dist` 覆盖到基于**当前存在**的 `andx-api:latest` 构建的新镜像（不要 `FROM` 不存在的 rollback tag）；先 `docker tag` 保留旧镜像；只覆盖 `api.image` 的 compose 文件；迁移用一次性 job `--profile full run --rm --no-deps --entrypoint node api dist/migrate.js run`；healthy + `/api/health` 200 后再切 `latest`；失败用 rollback compose 切回。
- 注意：旧镜像 `dist/` 可能没有 `migrate.js`（需要把通用迁移入口编进新 dist）；SSH 传 bash 脚本需无 BOM + LF；MySQL 字符串用单引号、join 列加表别名；生产冒烟数据必须清理（Redis `andx:interaction:web-session:<sha256(token)>`、测试表行）。
- 通用能力发布后同步更新 `docs/ops/`、环境变量校验与 compose/install 脚本，并写清回滚步骤；底座不得出现具体展项名称、字段、文案或状态机。
- 结论：先问“这是不是所有展项通用的能力？”答不上来就不要动底座。
