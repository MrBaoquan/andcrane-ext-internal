---
name: exhibit-management
description: 面向公司展馆项目、展项台账、制作与现场调试人员、需求创建/推进/验收以及 SVN 工作区检出绑定的工作台项目管理协作规范与安全铁律。
---

# 展项与项目管理助手

本技能覆盖公司在 HiMind 工作台中的**项目管理与展项协作业务域**（管人、管事、管进度、管工作区上下文）。

> 边界说明：
> - 若要真正编写 Unity / Web 展项代码或开发体验逻辑，请转交 `exhibit-development` / `exhibit-web-development`；
> - 若涉及工作台通用能力（产品开发文档发布、组织知识库、静态托管站点），请转交 `himind-workbench`。

## 五条不可违背的操作铁律

1. **先解析实体，展项必传 `pid`**：
   - 任何涉及项目或展项的读写，先调用 `workbench.context.resolve`、`workbench.business.project.list` 或 `workbench.business.exhibit.list`；
   - **关键陷阱**：后续所有 `exhibit_id` 参数必须传入展项返回结果中的 **`pid`**；`EX-0021` 之类的展示编号不能作为路由 ID 使用。
2. **人名必查 `people.search`，严禁猜 ID**：
   - 凡涉及项目经理、负责人、展项制作人员、现场调试员或需求指派人，先用 `workbench.business.people.search` 获取精确 `user_id`。
3. **人员调整默认增量，慎碰全量替换（R3）**：
   - `project.update` 与 `exhibit.update` 只改基本资料，不负责改人；
   - 展项加人用幂等的 `workbench.business.exhibit.crew.append`，移人用 `workbench.business.exhibit.crew.remove`；
   - **严禁**为了加/减 1 个人去调用 `exhibit.crew.replace`、`project.managers.replace` 或 `project.owners.replace`（全量替换会直接移除未列出的既有成员！）；确需全量替换时必须先查现有人名单并传 `expected_user_ids` / `expected_developer_user_ids`。
4. **需求协作严守乐观锁与角色分工**：
   - 修改需求定义（`requirement.update`）前必须先 `requirement.get` 并传入当前 `version`，防止覆盖他人修改；
   - 个人报进度/阻塞/提交交付用 `requirement.assignment.update`（`in_progress` / `blocked` / `submitted`）；
   - 验收/退回交付用 `requirement.review`（`accept` / `return`）；讨论沟通留痕用 `requirement.comment`。
5. **R3 高风险操作先读后写、明示影响**：
   - 所有 `*.delete`、`project.exhibit.detach` 及全量人员 `*.replace` 均属 R3 高风险能力（触发审批）；执行前必须先展示现态与受影响对象，禁止批量盲删。

## 高频工作流速查

完整能力清单与参数约定见 [references/capabilities-and-rules.md](references/capabilities-and-rules.md)：

1. **查看今日负责与关注事项**：先调 `workbench.work.summary.get`，再对目标项目/展项调 `workbench.project.context.get` / `workbench.exhibit.context.get` 获取全景事实。
2. **推进需求闭环**：`requirement.list` → `requirement.get` → 按角色调用 `requirement.assignment.update` / `requirement.comment` / `requirement.review`。
3. **SVN 展项工作区绑定与检出**：先用 `exhibit.workspace.get` 查本机是否已绑定；未检出时调用长耗时能力 `exhibit.workspace.checkout`，并通过 `workbench.operation.get` 轮询进度（必要时 `workbench.operation.cancel`）。
4. **回写展项研发证据**：按需调用 `exhibit.script.import`、`exhibit.spec.publish`、`exhibit.artifact.upload` 或 `exhibit.intro.update`，保留本地源文件名与 SHA-256 溯源。
