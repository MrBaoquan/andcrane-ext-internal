# 展项 SVN 诊断

`com.himind.exhibit-svn-support` 从通用工作日志迁入公司内部扩展源，仅经工作台分发。需要 HiMind Agent 0.3.95 或更新版本。新插件与展项开发工具独立启停，保留原有检出、绑定、状态同步和上传入口。

## 工作台操作

1. 打开「展项 SVN 诊断」，选择登记项目。需要核对工作副本时再选本机登记目录，填写报障展项和修订号。
2. 查阅网页的提交记录、投递回执和项目接收群设置。未核对的字段保留「尚未核查」。点击「核对证据」区分本地修订、人工记录和缺失项。目录最近变更修订可能与报障修订不同，排队记录无法证明送达。
3. 需要跟进时点击「预览跟进」。先核对交接记录、项目编号和摘要，再点击「确认投递到个人待办」。宿主验证当前用户、视图、渠道与项目授权。授权取消或来源冲突时，请检查原待办。页面不会自动重新投递。
4. 在「拟写答复」中填写问题，可附上已确认的项目流程。审阅草稿、出处和待确认事项。页面不发送群消息。

## 接口迁移

旧能力在 `com.himind.work-log` 中移除。调用方切到新命名空间，随插件分发的视图已完成切换。

| 旧能力 | 本插件能力 | 迁移要点 |
| --- | --- | --- |
| `work-log.feedback.svn.preview` | `exhibit-svn-support.preview` | 保留 `text`、`project_facts`。项目确认优先，内置两条规则、六个已审主题、三段帮助摘录。无法直接引用依据时返回 `manual_review`。 |
| `work-log.feedback.svn.inspect` | `exhibit-svn-support.inspect` | 保留 `diagnostic`，移除 `log_root`。返回修订、通知、群绑定三组事实、来源和建议。 |
| `work-log.feedback.svn.follow-up` | `exhibit-svn-support.follow-up` | 同一 `diagnostic` 重新核对并返回 `draft`、`message_refs`、`todo`。视图须经用户确认后才向 `host.todo.ingest.v1` 传递 `todo`。 |
| 无 | `exhibit-svn-support.projects` | 通过 SDK 调用 `workspace.registry.project.list`，只投影在用项目和本机登记目录的名称与编号。 |

- 仅接受登记的 `project_id` 和对应 `workspace_id`，禁止输入路径。核对目录使用本机 `svn info --xml --non-interactive`，工作副本不可读时显式提示。不会执行检出、更新、提交或修改 SVN 配置。
- 可手动填写全局唯一群消息引用，例如包含群和消息编号的组合标识。传入 `feedback_id` 时须指定 `source_kind=group`。该引用只供用户追溯，不授权读取群消息、私信或日志。插件不访问工作日志私有目录。旧 `wi-*` 和历史记录仍由工作日志只读呈现。
- 跟进要求在用项目。渠道为 `exhibit-svn`，来源键由群消息引用确定。未提供引用时以项目、展项和规范化修订号共同确定。重新核查仅更新页面中的诊断稿，待办摘要保持稳定。同事件同内容重放显示原待办和当前状态，异项目或摘要冲突由宿主拒绝。插件不保存个人待办状态，不委派 Mission。
- 帮助素材沿用原仓 `plugins/work-log/assets` 内的展项 SVN 条目，保留文章引用及主题审核信息。项目流程仅供当次本地拟答，不调用外部模型。

## 验证

在内部仓根目录运行以下命令。Go 测试使用独立临时目录，真实工作副本用例需要 PATH 中的 `svn` 和 `svnadmin`，缺失时明确跳过。UI 测试需要 Playwright，Windows 下使用已安装的 Edge。可用 `HIMIND_FRONTEND_ROOT` 指向已安装 Playwright 的前端目录。

```powershell
go test -count=1 ./...
go run ./tools/cmd/himind-repo-check
node --check plugins/exhibit-svn-support/ui/app.js
node plugins/exhibit-svn-support/tests/ui.mjs
```

浏览器测试启动真实 Go 插件，使用本地模拟的项目登记服务和待办回执，覆盖证据、用户确认、重放保留状态、冲突、取消和拟答。安装版宿主、工作台分发和线上 SVN 服务须另行验收。
