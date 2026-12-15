# 故障排查案例库

以下均为真实踩坑记录，按“症状 → 根因 → 修复 → 预防”整理。

---

## 1. 切英文完全没反应（个别节点）

**症状**：其它节点都切了，只有某些节点保持中文。

**根因**：`LocalizeSpriteEvent` 只在 `OnEnable` 和语言变化事件时刷新；节点未激活时不刷新
（`isActiveAndEnabled == false`）。另外 GameUI 可能在倒计时结束后把整窗关闭，检查时窗口已不在。

**修复/验证**：

- 先激活面板再断言 sprite。
- 打印组件 `enabled` 与 `gameObject.activeInHierarchy`，区分“组件禁用”与“节点未激活”。

**预防**：验证脚本必须在目标 UI 可见状态下运行，否则得到的是缓存 sprite。

---

## 2. 绑定了但 sprite 为空

**症状**：`LocalizeSpriteEvent` 存在、keyId 正确，运行时 `Image.sprite == null`。

**根因**（按出现频率）：

1. 表资产或表内资源**没有登记 Addressables** → 异步加载失败。
2. prefab 引用的表 GUID 是**旧表**（表被重建，GUID 已变）。
3. 表被重建后 **keyId 变化**，旧 keyId 查不到条目。
4. zh/en 条目缺失该 key（只建了单边）。

**修复**：

```csharp
// 1) 查表引用是否等于当前 Shared Data 的 GUID
string guid = AssetDatabase.AssetPathToGUID(AssetDatabase.GetAssetPath(collection.SharedData));

// 2) 逐条检查 Addressables
settings.FindAssetEntry(AssetDatabase.AssetPathToGUID(path)) != null

// 3) 缺失就重新写入，触发登记
collection.AddAssetToTable(localeIdentifier, entry.Id, sprite, false);
```

**预防**：重建表后必须重建绑定，不能只替换 GUID（keyId 也变了）。

---

## 3. Missing Prefab（嵌套预制体“丢失”）

**症状**：prefab 里某个节点显示 Missing Prefab，运行时报
`Can not find component ...` 或 `NullReferenceException`。

**根因**：嵌套实例的 `m_SourcePrefab` GUID 指向的源 prefab 被重新导入/替换，GUID 变了。
常见于 SVN 更新、资源被删除后重新添加。

**判定**：

```powershell
# 在工程内找旧 GUID 是否存在
Get-ChildItem Assets,Packages -Recurse -Filter *.prefab.meta |
  Where-Object { (Get-Content $_.FullName -Raw) -match $oldGuid }
```

**修复**：确认新 prefab 的内部 fileID 与旧引用一致后，把 prefab 内所有旧 GUID 替换为新 GUID。

```powershell
$txt = Get-Content $prefab -Raw -Encoding UTF8
$txt = $txt.Replace($oldGuid, $newGuid)
[System.IO.File]::WriteAllText($prefab, $txt, (New-Object System.Text.UTF8Encoding($false)))
```

**验证**：`PrefabUtility.GetPrefabInstanceStatus(go) == Connected`，`IsAnyPrefabInstanceRoot == true`。

**预防**：不要删除再重建 prefab；必须重建时保留原 `.meta`。

---

## 4. 大量 “referenced script is missing”

**症状**：Console 刷屏 `The referenced script on this Behaviour ... is missing!`，自定义组件全部失效。

**根因**：工程更新/清理把本地脚本文件删了（例如 `Packages/.../Scripts/XXX.cs`），而 prefab 仍按旧 GUID 引用。

**修复**：

1. 从 prefab 提取缺失脚本的 GUID：

```csharp
// m_Script: {fileID: 11500000, guid: <GUID>, type: 3}
Regex.Matches(txt, @"m_Script: \{fileID: 11500000, guid: ([0-9a-f]+), type: 3\}");
// AssetDatabase.GUIDToAssetPath(guid) 为空即为缺失
```

2. 重建同名 `.cs`，并手写 `.cs.meta`，`guid` 使用原值：

```yaml
fileFormatVersion: 2
guid: <原 GUID>
MonoImporter:
  externalObjects: {}
  serializedVersion: 2
  defaultReferences: []
  executionOrder: 0
  icon: {instanceID: 0}
  userData: 
  assetBundleName: 
  assetBundleVariant: 
```

3. 刷新后组件自动恢复，序列化字段（如 `chineseState`/`englishState`）保持不变。

**预防**：自定义脚本与 `.meta` 纳入版本控制；更新前备份。

---

## 5. 保存后改动“自己回滚”

**症状**：用 `PrefabUtility.SaveAsPrefabAsset` 保存成功，但关闭编辑器/关闭 Prefab Stage 后磁盘变回旧内容。

**根因**：目标 prefab 仍处于 **Prefab Stage** 打开状态，Stage 内存副本在关闭时覆盖磁盘。

**修复**：程序化编辑前关闭 Stage（打开主场景即可），保存后做文件级校验。

```csharp
PrefabStageUtility.GetCurrentPrefabStage(); // 应为 null
// 校验
File.ReadAllText(path).Contains(newTableGuid)
```

**预防**：把“Stage 必须关闭”写进流程检查点；保存后立即核对 GUID/数量。

---

## 6. 英文图与竖线/圆点不对齐

**症状**：英文标签整体偏左/偏右；圆环与线条分离；文字压线。

**根因**：

- 中英文图版式不同（中文 102×27 单行、英文 153×41 两行）。
- `LocalizedImageFitter(NativeSize)` 按像素改宽高，节点 pivot 为 (0.5,0.5) 时向两侧扩张。
- 中文图自带装饰圆环，占用左侧空间；英文图没有或位置不同。

**修复组合拳**：

1. 节点 `pivot.x = 0`，保持左边缘（宽度增长只向右）。
2. 对齐“可见内容”而不是矩形：量出中英文图的圆点中心/文字起点，必要时裁剪左侧透明留白，另存派生图。
3. 仍差几个像素时，用 `LocalizedAnchoredPositionOffset` 按语言微调 X/Y（中文 0）。
4. 圆环要求“贴线”时，保留中文图左侧圆点不动，仅把“文字+圆环”左移。

**预防**：让美术按中文同一画布尺寸交付英文图；若命名不同，先约定映射表。

---

## 7. 美术更新后，标题突然不切英文 / 进度条错位

**症状**：更新 `英文/` 目录后，部分 key 消失、标题不切、进度名偏移。

**根因**：新美术改了命名与内容（例如删除了面板标题英文图，只保留进度图），而旧绑定仍指向已不存在的 key。

**处理**：

1. 重新“生成图片表”，按**同名配对**得到新 key 集合。
2. 对没有英文资源、且产品决定保持中文的节点（如面板大标题）：**移除 Localize 组件**，保留序列化中文图。
3. 若标题保持中文，则固定英文副标题必须继续显示（不要启用 `hideInEnglish`）。
4. 对新增英文进度图：重新对齐圆点与竖线（见案例 6）。
5. 重新登记 Addressables，逐节点验证。

**预防**：美术交付前给出命名规范；更新后先 diff 目录清单再改绑定。

---

## 8. 序列帧动画英文状态是空的

**症状**：`你真棒 / 完成 / 失败 / 游戏结束` 等结算动画在英文下仍是中文。

**根因**：controller 里预留了 `英文版` state，但 clip 是空的（0 条 sprite 曲线、1 秒空片）。

**修复**：

1. 找到中文 clip 的 binding path 与帧率。
2. 用英文序列帧生成 `ObjectReferenceKeyframe[]`，写入 `英文版` clip，保持与中文相同时长/帧率。
3. 挂 `LocalizedAnimatorState`，配置 `chineseState` / `englishState = "英文版"`。

```csharp
AnimationUtility.SetObjectReferenceCurve(enClip, binding, keys);
enClip.frameRate = zhClip.frameRate;
```

**注意**：如果节点同时挂了 `LocalizeSpriteEvent`，动画每帧会覆盖 sprite，二者不要混用在同一个 Image 上。

---

## 9. 本地化表整体消失

**症状**：`LocalizationEditorSettings.GetAssetTableCollection("XXX_AssetTable") == null`；
`Assets/ArtAssets/Localization` 目录不存在；所有 Localize 节点的 sprite 变为 null。

**根因**：生成的表资产未纳入版本控制，被工作区更新/清理删除。

**修复**：

1. 重新执行“初始化 + 生成图片表 + 生成文本表”。
2. 重建所有绑定（不要复用旧 prefab 里的表 GUID）。
3. 重新登记 Addressables。
4. 验证通过后把 `Assets/ArtAssets/Localization/**` 纳入版本控制。

**预防**：表资产属于工程资产，必须提交；生成脚本可在 CI/文档中复现。

---

## 10. Locale 代码大小写

**症状**：英文正常，切回中文无效；Console 报找不到语言代码。

**根因**：代码写 `zh-Hans`，Locale 资产是 `zh-hans`，`AvailableLocales.GetLocale` 区分大小写。

**修复**：统一小写 `zh-hans` / `en`，并在 `LanguageSetter` 的默认值、注释、PlayerPrefs 默认值中保持一致。

---

## 11. 换语言后按钮高亮/按下图仍是中文

**症状**：按钮常态图切换了，但悬停/按下仍是中文图。

**根因**：`Button.transition = SpriteSwap`，状态图由 `spriteState` 单独持有。

**修复**：挂 `LocalizedButtonSpriteSwap`，配置 `assetTableName`、`highlightedKey`、`pressedKey`、`disabledKey`。
它会在语言切换时异步加载并写回 `button.spriteState`。
