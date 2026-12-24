# 开发循环

## 单轮步骤

1. 选择规格中的一个需求或一个紧密相关模块。
2. 读取 UNIHPer 源码、场景和资源配置，完成下方资源映射，再决定修改位置。
3. 获取工作区写 Lease，记录起始 SVN revision。
4. 做最小可回滚修改；保留 `.meta` 和 GUID。
5. 刷新 Unity、编译并读取 Console。存在编译错误或新增异常立即修复。
6. 运行最小 EditMode/PlayMode 测试；UI 和交互变化截图。
7. 对照需求 acceptance，不满足则继续本轮或拆下一轮。
8. 释放 Lease，生成 Checkpoint 和证据。

## 第 0 步：确认 MCP 就绪

先核对本轮 `exhibit.project.inspect` 的 `mcp` 和 `asset_inventory`。直接进入 `development` 或接力时，用当前工作区根目录重新调用。插件或能力不可用、旧版没有盘点时，只读人工核对工程文件、心跳与可访问的 MCP 实例，写明限制。核对步骤如下。

1. 读 `%USERPROFILE%\.unity-mcp\unity-mcp-status-*.json`；
2. 确认存在指向当前工程的记录、`reloading: false`；
3. 比对 `unity_version` 与工程 `ProjectSettings/ProjectVersion.txt`；
4. 工程未打开时，按 `ProjectVersion.txt` 的版本启动对应 Unity，等心跳就绪后再继续。

完整判定规则见 `unihper-unity-development` 十三、13.1。MCP 不可用而继续改代码，等于放弃验证环节。

## 写入前的资源映射

每条需求都要回答下列问题。运行证据先写待验证项，跑过后再填结果。

| 需求 | 已有页面、具体节点与媒体 | 加载方式 | 缺口 | 运行证据 |
| --- | --- | --- | --- | --- |
| 示例 REQ-03 点击展品看详情并返回 | `UI Prefabs/Windows/首页.prefab` 的 `列表/展品`，`详情.prefab` 的 `内容/播放器` 和 `返回`，`视频/展品.mp4` | 从工程配置核对页面资源键、打开入口和 VideoPlayer 的 clip 或 URL | 原页面齐全，只缺点击、播放和返回事件绑定 | 待验证首页到详情、视频帧推进及返回后的截图 |

1. 核对 `ui_prefabs`、`other_prefabs`、`videos`、`audio`、`animations` 和相关图片。分类的 `truncated` 只表示样例省略。`scan_truncated`、非零 `read_errors` 或 `skipped_links` 表示覆盖受限。只读补查授权工程内的目录、场景、Prefab、资源配置与实例，不跟随链接。零计数也要核实场景内嵌页面和动态加载路径。
2. 记录实际工程相对路径、层级路径、组件、事件、资源键或 GUID 与原媒体来源。逐个展开 `UIPrefabs` 或 `UI Prefabs` 下的 Windows、弹窗及二级页，核对进入、切换、返回和复位。不能凭文件名、示例或同名空对象推断绑定。
3. 已有成品必须在原节点上接线。禁止保留空壳再用全屏 Canvas、OnGUI 或代码绘图覆盖原页面，也不能用静帧、计时器代替原视频。模拟硬件只接入输入适配层，继续使用原美术和媒体。
4. 只有用户明确授权替换或核实无可用素材时才最小补齐。记录授权来源或查过的目录、配置与不可用原因，列出补齐范围。未核实的缺口保持阻塞。

## 单轮改动边界

- 一轮只处理一个需求或一个紧密相关模块，不夹带无关重构。
- 修改前记录文件、场景、Prefab 和资源范围。
- 不修改工程范围外的文件，不动 `Library`、`Temp`、`Logs` 和包缓存。

## 验证顺序

固定按以下顺序推进，前一步不过不进入下一步：

1. 编译（`refresh_unity` + `read_console`）
2. EditMode 测试
3. PlayMode 测试（必须走真实 UI 事件链，不能直接调业务方法）
4. Console 复查（无新增 error / exception）
5. 截图（UI 或交互变化）

测试在 PlayMode 之前失败时，先修好再继续，不要"先跑通 PlayMode 再看看"。

## 必须记录的现象

以下几类现象容易被误判为"工具故障"而跳过验证，实际都有明确处理方式，必须记录现象而不是静默重试：

- 连接类报错（`No Unity Editor instances found`、`Request timed out`）：先分类再重试；
- 测试框架自身抛出的异常（例如 `PlaymodeLauncher` 在通过 API 停止 PlayMode 时的 `NullReferenceException`）：属于包内问题，与展项代码无关，要写明并排除在回归之外；
- Unity 在 `Assets/` 留下的 `InitTestScene*.unity`：收尾清理。

## 停止条件

- 规格歧义或缺少业务事实：停止并写入 unknowns。
- 目标工程 API 与官方 Skill 示例不一致：以工程源码为准，先核对再改。
- 必需资源、场景或工具链缺失且无法按上述规则补齐时，记录阻塞及解除条件。
- 需要迁移、删除、提交、发布或工作区外写入：请求用户确认。

## 结果

每轮留下改动范围、验证命令、Console 结论、需求覆盖、证据路径和下一轮目标。接力时按需求传递上述映射、规格与工程修订、已验证和待核实部分。接手者对照当前工程复核差异后继续，不能只传“页面已完成”。
