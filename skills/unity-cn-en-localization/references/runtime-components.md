# 运行时组件

以下组件按“可直接落地”的方式给出。放在工程程序集内（需能引用 `Unity.Localization`），例如 `Packages/com.parful.collabhub/深圳科技馆/Scripts/`。

---

## 1. LanguageSetter（切换入口）

关键点：Locale 代码小写、启动恢复偏好、协程等待初始化、按钮 siblingIndex 映射。

```csharp
public class LanguageSetter : MonoBehaviour
{
    public string languageCode { get; private set; } = "zh-hans";

    void Start()
    {
        var buttons = transform.GetComponentsInChildren<Button>(true);
        foreach (var b in buttons)
        {
            b.onClick.AddListener(() => OnSwitch(b));
            b.interactable = false;
        }
        if (buttons.Length > 0) buttons[buttons.Length - 1].interactable = true;

        string saved = PlayerPrefs.GetString("SelectedLanguage", "zh-hans");
        if (string.IsNullOrEmpty(saved)) saved = "zh-hans";
        SetLanguage(saved);
    }

    private void OnSwitch(Button item)
    {
        SetLanguage(item.transform.GetSiblingIndex() == 0 ? "en" : "zh-hans");
        var buttons = transform.GetComponentsInChildren<Button>(true);
        for (int i = 0; i < buttons.Length; i++)
            buttons[i].interactable = item != buttons[i];
    }

    public void SetLanguage(string code)
    {
        StartCoroutine(SetLocaleCoroutine(code));
    }

    private IEnumerator SetLocaleCoroutine(string code)
    {
        yield return LocalizationSettings.InitializationOperation;
        var locale = LocalizationSettings.AvailableLocales.GetLocale(code); // zh-hans / en
        if (locale == null)
        {
            Debug.LogError("Locale not found: " + code);
            yield break;
        }
        LocalizationSettings.SelectedLocale = locale;
        PlayerPrefs.SetString("SelectedLanguage", code);
        PlayerPrefs.Save();
        languageCode = code;
    }
}
```

> 常见 bug：`zh-Hans` 大小写与 Locale 资产不一致，`GetLocale` 返回 null，中文切不回去。

---

## 2. LocalizedAnimatorState（序列帧动画按语言切 state）

适用：同一 controller 内已有 `默认/打开/出现` 与空 `英文版` state。

```csharp
using UnityEngine;
using UnityEngine.Localization;
using UnityEngine.Localization.Settings;

[RequireComponent(typeof(Animator))]
public class LocalizedAnimatorState : MonoBehaviour
{
    public string chineseState;
    public string englishState = "英文版";

    private Animator m_Animator;
    private bool m_Subscribed;

    private void Awake() { m_Animator = GetComponent<Animator>(); }

    private void OnEnable()
    {
        Subscribe();
        PlayForCurrentLocale();
    }

    private void Start() { PlayForCurrentLocale(); }

    private void OnDisable() { Unsubscribe(); }

    private void Subscribe()
    {
        if (m_Subscribed) return;
        LocalizationSettings.SelectedLocaleChanged += OnLocaleChanged;
        m_Subscribed = true;
    }

    private void Unsubscribe()
    {
        if (!m_Subscribed) return;
        LocalizationSettings.SelectedLocaleChanged -= OnLocaleChanged;
        m_Subscribed = false;
    }

    private void OnLocaleChanged(Locale locale) { PlayForCurrentLocale(); }

    public void PlayForCurrentLocale()
    {
        if (m_Animator == null) m_Animator = GetComponent<Animator>();
        if (m_Animator == null || m_Animator.runtimeAnimatorController == null) return;

        var locale = LocalizationSettings.SelectedLocale;
        bool isEnglish = locale != null && locale.Identifier.Code == "en";
        string state = isEnglish && !string.IsNullOrEmpty(englishState)
            ? englishState : chineseState;
        if (string.IsNullOrEmpty(state)) return;
        m_Animator.Play(state, 0, 0f);
    }
}
```

填充英文 clip 时保持与中文相同的帧率与总时长（例如 30fps、42/52/150 帧）。

---

## 3. LocalizedImageVisibility（按语言显隐图片）

适用：标题图本身已含英文时，隐藏固定英文副标题，避免重复。

```csharp
using UnityEngine;
using UnityEngine.UI;
using UnityEngine.Localization;
using UnityEngine.Localization.Settings;

[RequireComponent(typeof(Image))]
public class LocalizedImageVisibility : MonoBehaviour
{
    public bool hideInEnglish = true;
    public bool hideInChinese = false;

    private Image m_Image;
    private bool m_Subscribed;

    private void Awake() { m_Image = GetComponent<Image>(); }
    private void OnEnable() { Subscribe(); Apply(); }
    private void Start() { Apply(); }
    private void OnDisable() { Unsubscribe(); }

    private void Subscribe()
    {
        if (m_Subscribed) return;
        LocalizationSettings.SelectedLocaleChanged += OnLocaleChanged;
        m_Subscribed = true;
    }

    private void Unsubscribe()
    {
        if (!m_Subscribed) return;
        LocalizationSettings.SelectedLocaleChanged -= OnLocaleChanged;
        m_Subscribed = false;
    }

    private void OnLocaleChanged(Locale locale) { Apply(); }

    public void Apply()
    {
        if (m_Image == null) m_Image = GetComponent<Image>();
        if (m_Image == null) return;
        bool isEnglish = LocalizationSettings.SelectedLocale != null
            && LocalizationSettings.SelectedLocale.Identifier.Code == "en";
        m_Image.enabled = isEnglish ? !hideInEnglish : !hideInChinese;
    }
}
```

> 只切 `Image.enabled`，不要 `SetActive(false)`，否则组件无法再接收语言事件。

---

## 4. LocalizedAnchoredPositionOffset（按语言平移）

适用：英文图与中文图版式不同，需要整体左移/下移对齐线条与圆点。

```csharp
using UnityEngine;
using UnityEngine.Localization;
using UnityEngine.Localization.Settings;

[RequireComponent(typeof(RectTransform))]
public class LocalizedAnchoredPositionOffset : MonoBehaviour
{
    public float englishOffsetX = -10f;
    public float englishOffsetY = 0f;
    public float chineseOffsetX = 0f;
    public float chineseOffsetY = 0f;

    private RectTransform m_Rect;
    private Vector2 m_BasePosition;
    private bool m_Captured;
    private bool m_Subscribed;

    private void Awake() { Capture(); }
    private void OnEnable() { if (!m_Captured) Capture(); Subscribe(); Apply(); }
    private void Start() { Apply(); }
    private void OnDisable() { Unsubscribe(); }

    private void Capture()
    {
        m_Rect = GetComponent<RectTransform>();
        if (m_Rect == null) return;
        m_BasePosition = m_Rect.anchoredPosition;
        m_Captured = true;
    }

    private void Subscribe()
    {
        if (m_Subscribed) return;
        LocalizationSettings.SelectedLocaleChanged += OnLocaleChanged;
        m_Subscribed = true;
    }

    private void Unsubscribe()
    {
        if (!m_Subscribed) return;
        LocalizationSettings.SelectedLocaleChanged -= OnLocaleChanged;
        m_Subscribed = false;
    }

    private void OnLocaleChanged(Locale locale) { Apply(); }

    public void Apply()
    {
        if (m_Rect == null) m_Rect = GetComponent<RectTransform>();
        if (m_Rect == null) return;
        if (!m_Captured) Capture();
        if (m_Rect == null) return;

        bool isEnglish = LocalizationSettings.SelectedLocale != null
            && LocalizationSettings.SelectedLocale.Identifier.Code == "en";
        float ox = isEnglish ? englishOffsetX : chineseOffsetX;
        float oy = isEnglish ? englishOffsetY : chineseOffsetY;
        m_Rect.anchoredPosition = new Vector2(m_BasePosition.x + ox, m_BasePosition.y + oy);
    }
}
```

Unity UI 中向上为正 Y：**下移 10px 写 `englishOffsetY = -10`**。
