# 展项与项目管理能力速查与安全契约

本清单对齐工作台 `ai_business_capabilities` 真实暴露契约，按场景分组：

## 1. 上下文与全景只读查询（安全幂等）

| 能力 ID | 用途与注意点 |
| --- | --- |
| `workbench.context.resolve` | 按项目名、展项名或 IP 解析当前用户可见的稳定业务实体 |
| `workbench.work.summary.get` | 读取当前用户负责或关注的项目、展项与需求摘要 |
| `workbench.business.project.list` / `workbench.project.context.get` | 查询项目列表与项目全景（展项、需求、健康度） |
| `workbench.business.exhibit.list` / `workbench.exhibit.context.get` | 查询展项列表与展项全景（成员、设备、需求、事件）；**必须取返回中的 `pid` 作为后续 `exhibit_id`** |
| `workbench.business.people.search` | 按姓名、用户 ID 或部门查询精确 `user_id` |

## 2. 项目与展项变更（注意 R3 边界）

| 能力 ID | 风险级 | 约束 |
| --- | --- | --- |
| `workbench.business.project.create` / `update` | 写 | `update` 仅改资料与中心归属，不改经理/负责人 |
| `workbench.business.exhibit.create` / `update` | 写 | `update` 仅改资料与归属，不改制作人员 |
| `workbench.business.project.exhibit.attach` | 写 | 将展项关联到指定项目 |
| `workbench.business.exhibit.crew.append` | 写（幂等） | 仅追加制作人员，不删已有成员（加人首选） |
| `workbench.business.exhibit.crew.remove` | 写（幂等） | 仅移出指定制作人员，不影响现场调试员与需求历史 |
| `workbench.business.project.managers.replace` / `owners.replace` | **R3 审批** | 全量替换，未列出者被移出；建议先查并携带 `expected_user_ids` |
| `workbench.business.exhibit.crew.replace` | **R3 审批** | 全量替换制作与调试人员；建议携带 `expected_developer_user_ids` |
| `workbench.business.project.exhibit.detach` | **R3 审批** | 解除展项与项目关联 |
| `workbench.business.project.delete` / `exhibit.delete` | **R3 审批** | 不可逆删除实体及关联关系，严禁未经确认执行 |

## 3. 需求协作闭环

| 能力 ID | 场景与关键参数 |
| --- | --- |
| `workbench.business.requirement.list` / `get` | 读取需求列表或单条完整内容、指派、评论与当前 `version` |
| `workbench.business.requirement.create` | 在展项（`exhibit_id` = `pid`）下创建需求并指定 `assignee_ids` |
| `workbench.business.requirement.update` | 修改需求定义与指派；**必须传入最新 `version` 乐观锁** |
| `workbench.business.requirement.assignment.update` | 当前用户推进状态（`in_progress` / `blocked` / `submitted`）并填 `completion_note` / `blocked_reason` |
| `workbench.business.requirement.review` | 验收（`accept`）或退回（`return`）成员交付并记录 `note` |
| `workbench.business.requirement.comment` | 添加 Markdown 讨论评论并通知参与者 |
| `workbench.business.requirement.cancel` / `reopen` | 取消未完成需求或重新打开已结束/取消的成员分配 |

## 4. SVN 工作区与展项研发交付物

| 能力 ID | 用途与注意点 |
| --- | --- |
| `workbench.business.exhibit.workspace.get` / `bind` | 查询或保存展项与本机 Agent 的工作区路径绑定 |
| `workbench.business.exhibit.workspace.checkout` | 检出展项 SVN 工作区并绑定（长耗时异步，需配 `workbench.operation.get` / `cancel`） |
| `workbench.exhibit.script.import` / `get` | 导入或查询不可变展项脚本版本 |
| `workbench.exhibit.spec.publish` / `get` | 发布或查询结构化展项开发规格（带本地文件名与 SHA-256） |
| `workbench.exhibit.artifact.upload` / `list` | 上传或检索截图、视频、测试报告等开发证据 |
| `workbench.exhibit.intro.update` | 回写 Markdown 展项介绍并记录源文件 SHA-256、模型与提示版本 |
