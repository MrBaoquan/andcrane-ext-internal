# 验证手册（MCP for Unity）

所有断言优先用 `execute_code`，截图用 `ScreenCapture.CaptureScreenshot`，日志用 `read_console`。
`execute_code` 使用 C# 6：不要用局部函数、不要 `var x = null`。

---

## 1. 环境就绪

```csharp
var locales = UnityEngine.Localization.Settings.LocalizationSettings.AvailableLocales.Locales;
foreach (var l in locales) Debug.Log(l.Identifier.Code);         // zh-hans / en
Debug.Log(UnityEngine.Localization.Settings.LocalizationSettings.SelectedLocale);
Debug.Log(UnityEngine.SceneManagement.SceneManager.GetActiveScene().name);
```

MCP 资源：`mcpforunity://editor/state` → `data.advice.ready_for_tools == true`。

---

## 2. 表引用一致性

```csharp
var col = UnityEditor.Localization.LocalizationEditorSettings.GetAssetTableCollection("XXX_AssetTable");
string want = UnityEditor.AssetDatabase.AssetPathToGUID(
    UnityEditor.AssetDatabase.GetAssetPath(col.SharedData));

foreach (var t in prefabRoot.GetComponentsInChildren<Transform>(true))
{
    var lse = t.GetComponent("UnityEngine.Localization.Components.LocalizeSpriteEvent");
    if (lse == null) continue;
    var so = new SerializedObject(lse);
    string got = so.FindProperty("m_LocalizedAssetReference.m_TableReference.m_TableCollectionName").stringValue;
    long key = so.FindProperty("m_LocalizedAssetReference.m_TableEntryReference.m_KeyId").longValue;
    Debug.Log(t.name + " table=" + got + " keyId=" + key + " ok=" + got.Contains(want));
}
```

期望：`ok=True` 且 `col.SharedData.GetEntry(key) != null`。

---

## 3. Addressables 覆盖

```csharp
var settings = AddressableAssetSettingsDefaultObject.Settings;
int missing = 0;
foreach (var e in col.SharedData.Entries)
{
    foreach (var tr in col.AssetTables)
    {
        var at = tr as AssetTable;
        var te = at.GetEntry(e.Id);
        if (te == null || string.IsNullOrEmpty(te.Guid)) continue;
        string p = AssetDatabase.GUIDToAssetPath(te.Guid);
        if (string.IsNullOrEmpty(p)) { missing++; continue; }
        if (settings.FindAssetEntry(AssetDatabase.AssetPathToGUID(p)) == null) missing++;
    }
}
Debug.Log("missing addressables = " + missing);   // 期望 0
```

同时检查表资产本身：

```csharp
settings.FindAssetEntry(AssetDatabase.AssetPathToGUID(
    AssetDatabase.GetAssetPath(col.SharedData))) != null
```

---

## 4. 运行时逐节点断言（中/英）

```csharp
// 传入目标根节点与期望目录
void Check(Transform root, string expectFolder)
{
    int total = 0, bad = 0;
    foreach (var im in root.GetComponentsInChildren<Image>(true))
    {
        if (!im.gameObject.activeInHierarchy) continue;
        total++;
        string p = im.sprite == null ? "NULL" : AssetDatabase.GetAssetPath(im.sprite);
        if (!p.Contains(expectFolder)) { bad++; Debug.Log("BAD " + im.gameObject.name + " -> " + p); }
    }
    Debug.Log("folder=" + expectFolder + " total=" + total + " bad=" + bad);
}
```

建议分两步：

1. `LocalizationSettings.SelectedLocale = zh;` → 等 2 秒 → 断言 `中文/`
2. `LocalizationSettings.SelectedLocale = en;` → 等 2 秒 → 断言 `英文/`（或派生目录）

注意：

- 只统计 `activeInHierarchy == true` 的节点；未激活节点不刷新属正常。
- 允许少量 `NULL`（透明占位、格子 `img_inner`），需人工确认名单。

---

## 5. 序列帧英文 clip

```csharp
var ctrl = AssetDatabase.LoadAssetAtPath<AnimatorController>(ctrlPath);
foreach (var layer in ctrl.layers)
 foreach (var st in layer.stateMachine.states)
 {
     var clip = st.state.motion as AnimationClip;
     int keys = 0;
     foreach (var b in AnimationUtility.GetObjectReferenceCurveBindings(clip))
         if (b.propertyName == "m_Sprite")
             keys = AnimationUtility.GetObjectReferenceCurve(clip, b).Length;
     Debug.Log(st.state.name + " keys=" + keys + " len=" + clip.length);
 }
```

期望：`英文版` 的 `keys > 0`，`len` 与中文状态一致。

---

## 6. 截图

```csharp
ScreenCapture.CaptureScreenshot("C:/.../capture.png");
```

工程 UI 常因倒计时/流程自动关闭，抓图建议：

1. 通过真实入口进入界面（例如点击“开始挑战”）。
2. 检测到目标根 `activeInHierarchy == true` 后立即 `EditorApplication.isPaused = true;` 冻结。
3. 截图 → 检查文件存在。
4. 切换语言后再抓一张；结束前 `isPaused = false`。

---

## 7. 文件级校验（不依赖 Unity）

```powershell
# 表 GUID 是否一致
$sdGuid = (Select-String "Shared Data.asset.meta" -Pattern '^guid: (.+)').Matches.Groups[1].Value
Select-String "XXX.prefab" -Pattern $sdGuid | Measure-Object   # 期望 > 0

# 旧 GUID 是否清零
Select-String "XXX.prefab" -Pattern $oldGuid | Measure-Object  # 期望 0
```

```python
# 检查 prefab 内缺失脚本 GUID
import re
txt=open(prefab,encoding='utf-8').read()
guids=set(re.findall(r'm_Script: \{fileID: 11500000, guid: ([0-9a-f]+)',txt))
# 逐个对照 .meta 是否存在
```

---

## 8. 验收输出模板

```text
Locale: zh-hans / en           OK
表: XXX_AssetTable             entries=N
表引用 GUID                   全部指向当前 Shared Data
Addressables                  missing=0
中文 sprite                   全部 中文/  (bad=0)
英文 sprite                   全部 英文/  (bad=0)
动画 英文版                    keys>0, 时长一致
布局                          与线条/圆点对齐
Console                      无 Missing Script / 无 Table not found
截图                          zh.png / en.png
备份                          <路径>
```
