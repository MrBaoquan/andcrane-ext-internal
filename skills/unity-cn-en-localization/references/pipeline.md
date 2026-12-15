# 接入流水线（可执行步骤）

本文件给出从“装好包”到“中英文双向可验证”的可执行路径。命令以 Unity Editor API 为主，菜单路径仅作对照；通过 MCP `execute_code` 调用时使用 C# 6 语法。

## 0. 环境确认

```csharp
// 包与 Locale
var ls = UnityEngine.Localization.Settings.LocalizationSettings.AvailableLocales.Locales;
foreach (var l in ls) Debug.Log(l.Identifier.Code); // 期望 zh-hans / en
```

- `Assets/Localization/LocalizationSettings.asset` 存在
- Addressables 已安装，存在 `Localization-*` 组
- MCP `mcpforunity://editor/state` 的 `advice.ready_for_tools == true`

## 1. 初始化工具

菜单：`Tools/中英文切换/初始化中英文切换工具`

等价调用（幂等）：

```csharp
var t = System.Type.GetType("LocalizationSetup.LocalizationTableGenerator");
var m = t.GetMethod("GenerateTables", BindingFlags.Public | BindingFlags.Static);
m.Invoke(null, null);
```

作用：确保 Addressables 设置、Locale、工具目录与翻译 txt 示例存在。

## 2. 生成图片表

前提：在 **Prefab 编辑模式** 打开目标 prefab。

菜单：`Tools/中英文切换/生成图片表`

```csharp
var t = System.Type.GetType("AutoGenerateAssetTable");
var m = t.GetMethod("GenerateAssetTableCore", BindingFlags.Public | BindingFlags.Static);
var result = m.Invoke(null, null); // 返回新增/跳过统计
```

规则：

- 表名 = 当前 Stage prefab 名 + `_AssetTable`
- 扫描 `中文/<prefabName>` 与 `英文/<prefabName>`
- **只取同名文件配对**；单边缺失整组跳过

> 嵌套 prefab 必须单独打开子 prefab 生成/绑定。

## 3. 生成文本表

翻译文件：`Assets/ArtAssets/Textures/中英文切换/中英文翻译.txt`

格式：

```
开始 Start
提示语 This is a hint
```

菜单：`Tools/中英文切换/生成文本表`（生成 `UI Strings`）

## 4. 绑定事件

菜单：`Tools/中英文切换/绑定当前界面中英文切换事件`

```csharp
var binder = System.Type.GetType("AutoBindLocalizationEvents");
var ms = binder.GetMethod("BindSpriteEventsCore", BindingFlags.Public | BindingFlags.Static);
var r = ms.Invoke(null, new object[] { prefabRoot });
// 文本：BindSelectedCore(root)
```

解析顺序（决定用哪张表）：

1. 当前 prefab 名 `_AssetTable`（且表内确实收录该 sprite GUID）
2. 图片所在目录名 `_AssetTable`
3. 兜底 `Assets Table`

绑定内容包括：

- `LocalizeSpriteEvent`（在 Image 上）
- `LocalizedImageFitter`
- 两个持久化监听：`Image.sprite` + `Fitter.OnSpriteChanged`
- Button 的 SpriteSwap 状态图为 `LocalizedButtonSpriteSwap`

## 5. 手工绑定模板（适用于图片不在切换目录的情况）

```csharp
string tableGuid = AssetDatabase.AssetPathToGUID(
    AssetDatabase.GetAssetPath(collection.SharedData));
var entry = collection.SharedData.GetEntry(keyName);

var lse = img.gameObject.AddComponent(lseType);
var so = new SerializedObject(lse);
so.FindProperty("m_LocalizedAssetReference.m_TableReference.m_TableCollectionName")
  .stringValue = "GUID:" + tableGuid;
so.FindProperty("m_LocalizedAssetReference.m_TableEntryReference.m_KeyId")
  .longValue = entry.Id;
var kp = so.FindProperty("m_LocalizedAssetReference.m_TableEntryReference.m_Key");
if (kp != null) kp.stringValue = "";
so.ApplyModifiedPropertiesWithoutUndo();

var fitter = img.gameObject.AddComponent(fitType);
// 持久化监听
var evt = (UnityEvent<Sprite>)lseType.GetProperty("OnUpdateAsset").GetValue(lse, null);
var mImg = typeof(Image).GetProperty("sprite").GetSetMethod();
var del = Delegate.CreateDelegate(typeof(UnityAction<Sprite>), img, mImg);
UnityEventTools.AddPersistentListener<Sprite>(evt, (UnityAction<Sprite>)del);
var mFit = fitType.GetMethod("OnSpriteChanged");
var del2 = Delegate.CreateDelegate(typeof(UnityAction<Sprite>), fitter, mFit);
UnityEventTools.AddPersistentListener<Sprite>(evt, (UnityAction<Sprite>)del2);
```

## 6. Addressables 登记检查与修复

```csharp
var settings = AddressableAssetSettingsDefaultObject.Settings;
foreach (var entry in collection.SharedData.Entries)
{
    foreach (var tableRef in collection.AssetTables)
    {
        var table = tableRef as AssetTable;
        var te = table.GetEntry(entry.Id);
        if (te == null || string.IsNullOrEmpty(te.Guid)) continue;
        string path = AssetDatabase.GUIDToAssetPath(te.Guid);
        if (string.IsNullOrEmpty(path)) { /* 资源缺失 */ continue; }
        string ag = AssetDatabase.AssetPathToGUID(path);
        if (settings.FindAssetEntry(ag) == null)
        {
            var sp = AssetDatabase.LoadAssetAtPath<Sprite>(path);
            collection.AddAssetToTable(
                new LocaleIdentifier(table.LocaleIdentifier.Code), entry.Id, sp, false);
        }
    }
}
AssetDatabase.SaveAssets();
```

注意：

- 表资产（Shared Data + 各语言表）也必须在 Addressables 组内。
- `RefreshAddressables(true)` 只刷新已跟踪项，历史遗漏条目要用 `AddAssetToTable` 重新写入。

## 7. 美术更新后的重建

当 `英文/` 目录被替换（新增/删除文件）：

1. 重新执行“生成图片表”（同名配对）。
2. 删除或忽略不再存在的 key 的绑定。
3. 对不再有英文图的节点（如面板大标题）**移除 Localize 组件**，保留中文序列化图。
4. 如标题保持中文，则不要隐藏固定英文副标题（否则英文模式下只剩中文）。
5. 重新检查 Addressables 与运行时 sprite。

## 8. Prefab Stage 安全规则

- 工具生成/绑定需要 Stage。
- 程序化 `LoadPrefabContents` 前**关闭 Stage**，否则关闭 Stage 时会把内存中的旧副本写回磁盘，覆盖刚保存的结果。
- 保存后立刻做文件级校验：表 GUID、组件数量。

## 9. 切换代码

```csharp
yield return LocalizationSettings.InitializationOperation;
var locale = LocalizationSettings.AvailableLocales.GetLocale("en"); // 小写
LocalizationSettings.SelectedLocale = locale;
PlayerPrefs.SetString("SelectedLanguage", "en");
```

组件化实现见 `runtime-components.md`。
