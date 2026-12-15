---
name: unity-cn-en-localization
description: 在 Unity 工程中接入并验证中英文切换（图片、文本、序列帧动画、布局偏移）。用户提到中英文切换、本地化、Localization、切英文没反应、Missing Prefab、英文图片缺失、语言切换按钮时使用。
---

# Unity 中英文切换接入助手

## 目标

把“装了本地化包但没接通”的工程，做成可运行、可验证、可维护的中英文切换链路：

- 图片切换（UI 切图）
- 文本切换（TMP / UGUI）
- 序列帧动画切换（Animator state）
- 布局补偿（左右/上下偏移、尺寸适配）
- PlayMode 证据（sprite 路径断言 + 截图 + Console 干净）

## 适用范围

- Unity 2021.3+（本技能在 2023.1.0f1 上验证）
- `com.unity.localization` 1.4.x
- `com.software.localizationtools`（CnEnSwitch Tools）1.8.x
- UNIHPer 工程可作为宿主，但流程不依赖其生命周期
- 自动化验证优先使用 MCP for Unity（`execute_code` / `read_console` / `manage_editor`）

## 事实源与边界

1. **美术资源是事实源**：中文图、英文图、序列帧。不要用程序生成图替代美术交付；美术交付后只做“对齐/裁剪/留白”这类派生资源，并另存副本，不覆盖原图。
2. **表与组件是运行时事实源**：`AssetTable`/`StringTable` + prefab 上的 `LocalizeSpriteEvent`/`LocalizeStringEvent`。
3. **Addressables 是加载前提**：表资产与表内资源都必须登记；否则表现为“绑定了但 sprite 为空”。
4. **改前必须备份**：prefab、表资产、脚本、被修改的美术图。
5. 不提交、不推送、不上传任何文件。

## 命名与配对规则

| 项目 | 规则 |
| --- | --- |
| Locale 代码 | 统一小写：`zh-hans`、`en`；`GetLocale` 大小写敏感 |
| 图片目录 | `Assets/ArtAssets/Textures/中英文切换/中文/<预制体名>/`、`.../英文/<预制体名>/` |
| 图片配对 | **按文件名相同**配对；单边缺失则整组跳过（这是最常见的“英文没切”原因） |
| 图片表名 | `<预制体名>_AssetTable`（在 Prefab Stage 中对当前 prefab 生成） |
| 文本表 | `UI Strings`；翻译文件 `Assets/ArtAssets/Textures/中英文切换/中英文翻译.txt`，每行 `中文 英文`，Key 为中文原文 |
| 切换 API | `LocalizationSettings.SelectedLocale = locale;` |

## 标准流程

### 阶段 0：环境与备份

1. 确认包：`com.unity.localization`、`com.software.localizationtools`、Addressables。
2. 确认 `LocalizationSettings.asset` 与 Locale（`zh-hans`、`en`）存在。
3. 确认 MCP for Unity 就绪（`editor/state` 的 `ready_for_tools`）。
4. 备份本次将改动的 prefab、`Assets/ArtAssets/Localization/**`、相关脚本与美术图。

### 阶段 1：初始化工具与表

菜单（或等价 Editor API）：

```text
Tools/中英文切换/初始化中英文切换工具
Tools/中英文切换/生成图片表        （必须处于 Prefab 编辑模式）
Tools/中英文切换/生成文本表
Tools/中英文切换/绑定当前界面中英文切换事件
```

要点：

- 生成图片表时，表名取决于**当前 Prefab Stage 的 prefab 名**，先打开目标 prefab。
- 工具按“预置体名表 → 图片目录名表 → Assets Table”解析；图片来源目录决定归属表。
- **嵌套 prefab 实例内部无法从父 prefab 绑定**，必须打开子 prefab 单独绑定。
- 工具完成后**关闭 Prefab Stage**：程序化 `LoadPrefabContents` 保存后，残留 Stage 会在关闭时覆盖保存结果。

### 阶段 2：文本与图片绑定

- 文本：`LocalizeStringEvent` + `OnUpdateString → TMP_Text.text / Text.text`。
- 图片：`LocalizeSpriteEvent` + `OnUpdateAsset → Image.sprite`，并挂 `LocalizedImageFitter`。
- 绑定后逐个检查表引用：`m_TableCollectionName` 的 GUID 必须等于当前 `Shared Data` 的 GUID，`m_KeyId` 必须存在于表内。

### 阶段 3：运行时切换组件

`LanguageSetter` 必须满足：

- 使用 `zh-hans`（不是 `zh-Hans`）
- 启动时从 `PlayerPrefs["SelectedLanguage"]` 恢复
- 切换在协程里 `yield return LocalizationSettings.InitializationOperation`
- 子按钮 siblingIndex 与语言映射固定（0=英文，1=中文）

### 阶段 4：序列帧动画（如有）

很多工程的 controller 已预留空 `英文版` state：

1. 检查 controller 的 state（常见 `默认/打开/出现` + `英文版`）。
2. 用英文序列帧填充 `英文版` clip，帧率/时长与中文 clip 对齐。
3. 挂 `LocalizedAnimatorState`，配置 `chineseState`/`englishState`。
4. 常见节点：你真棒、完成、失败、游戏结束。

### 阶段 5：布局补偿（如有）

- `LocalizedImageFitter` 的 `NativeSize` 会按图片像素改尺寸；节点 pivot 为 (0.5,0.5) 时会向两侧扩张，导致与线条/圆点错位。
- 需要保持左对齐时，把 label 的 `pivot.x = 0` 并保持原左边缘。
- 需要按语言微调时，挂 `LocalizedAnchoredPositionOffset`（中文 0，英文可配 X/Y）。

### 阶段 6：Addressables 登记

- 逐条检查：表资产（Shared Data + 各语言表）与表内每个 sprite 是否 `FindAssetEntry != null`。
- 缺失时用 `collection.AddAssetToTable(locale, keyId, sprite, false)` 重新写入，触发自动登记。
- 只调用 `RefreshAddressables(true)` 不一定能把历史条目补齐。

### 阶段 7：验证（不得跳过）

1. PlayMode 中逐节点断言 sprite 路径：中文必须落在 `中文/`，英文必须落在 `英文/`。
2. 统计激活图片的空 sprite 数，确认剩余为空的是透明占位/格子。
3. Console 无 Missing Script、无本地化加载错误。
4. 中英文各至少一张截图。
5. 切回中文再验一遍（双向）。

详细步骤与代码见：

- [references/pipeline.md](references/pipeline.md)
- [references/runtime-components.md](references/runtime-components.md)
- [references/pitfalls.md](references/pitfalls.md)
- [references/verification.md](references/verification.md)

## 故障排查速查

| 症状 | 最常见根因 | 处理 |
| --- | --- | --- |
| 切英文没反应 | 节点未激活，`LocalizeSpriteEvent` 不刷新 | 激活面板后验证；或检查组件是否 enabled |
| 绑定了但 sprite 为空 | 表或表内资源未登记 Addressables | 重新 `AddAssetToTable` 并复查 `FindAssetEntry` |
| 组件引用旧表 GUID | 表被重建，keyId 也变了 | 重建绑定而不是只改 GUID |
| Missing Prefab | 源 prefab 被重新导入，GUID 变了 | 用内部 fileID 相同的现有 prefab 重连 GUID |
| 大量 “referenced script is missing” | 脚本被更新删除 | 从 prefab 提取旧 GUID，按原 GUID 重建 .cs.meta |
| 英文图整体偏右/偏左 | 中英文图版式/留白不同 + NativeSize | 对齐可见文字或圆点，必要时派生裁剪副本 |
| 英文标题双行与副标题重复 | 标题图本身已含英文 | 英文模式隐藏固定副标题，或让标题保持中文 |
| 保存后改动“自己回滚” | 残留 Prefab Stage 覆盖保存 | 编辑前关闭 Stage，保存后确认磁盘 GUID |

## 验收清单（可复制）

```text
[ ] Locale: zh-hans / en 存在且 SelectedLocale 可切换
[ ] 图片表/文本表存在，表引用 GUID 指向当前 Shared Data
[ ] 所有目标节点 Localize* 组件 keyId 有效
[ ] Addressables: 表资产 + 表内资源全部 FindAssetEntry != null
[ ] 中文模式：目标节点 sprite 全部在 中文/ 目录
[ ] 英文模式：目标节点 sprite 全部在 英文/ 目录
[ ] 动画节点：英文版 state 非空，时长与中文一致
[ ] 布局：与线条/圆点对齐，无裁切
[ ] Console: 无 Missing Script / 无 Table not found
[ ] 截图：中文 1 张 + 英文 1 张
[ ] 备份目录已记录
```
