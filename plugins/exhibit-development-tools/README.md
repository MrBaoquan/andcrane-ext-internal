# 展项开发工具

项目级确定性插件，服务 Unity 与 H5 展项开发流程。H5 能力以 MyriadBox CLI 为唯一执行契约。

## 能力

- `exhibit.script.parse`：解析 `.docx`、`.txt`、`.md`、`.json` 脚本。
- `exhibit.script.spec.validate`：校验开发规格结构。
- `exhibit.project.inspect`：识别 Unity/UNIHPer 工程、MCP 状态，盘点已有页面和媒体。
- `exhibit.web.project.inspect`：检查 H5 manifest、框架、配置、媒体与 Provider。
- `exhibit.web.experience.inspect`：检查禁用套话、按钮文案、动画事件依赖、reduced-motion 与动态信号。
- `exhibit.web.template.list|inspect|create`：读取和实例化版本化开始模板。
- `exhibit.web.dev.start|status|stop`：管理 MyriadBox AI 调试会话和 WebView2 CDP；`provider=true` 可在浏览器模式挂载真实 Provider。
- `exhibit.web.build`：构建 Web、Windows dist 与 Android arm64 APK，支持统一多目标输出。
- `exhibit.web.dist.verify`：校验启动器、固定 Core、内容和 manifest，拒绝分发元数据。
- `exhibit.web.apk.verify`：校验 Android arm64 APK 的展项载荷、IODevice `.so`、包信息与签名。
- `exhibit.web.android.install|launch|logs|cdp`：安装、启动、读取日志并转发 Android Debug WebView CDP。
- `exhibit.web.logs.read`：读取最近展项日志。
- `exhibit.runtime.smoke`：验证 WebBridge HTTP/WebSocket、写入和安全停止。
- `exhibit.evidence.pack`：计算证据大小和 SHA-256。

插件不访问工作台、不管理 SVN、不执行任意 Shell。所有本地命令都通过结构化输入和显式 CLI 路径执行；Core 软件发布由官方 `software-distribution` 能力负责，展项不接分发。

## Unity 资源盘点

`exhibit.project.inspect(project_root)` 保持 `exhibit-unity-project-inspection.v1`，0.6.2 增加可选结果 `asset_inventory`。盘点只枚举 `Assets` 的目录项，跳过链接、目录联接和缓存目录，不打开资源文件，不修改工程。原有版本、清单与心跳检查独立保留。

| 分类 | 识别范围 | 最多示例 |
| --- | --- | --- |
| `ui_prefabs` | 任意层级的 `UIPrefabs` 或 `UI Prefabs` 目录及子目录中的 Prefab，含 Windows 和二级页面 | 8 |
| `videos` | 视频文件 | 8 |
| `other_prefabs`、`audio`、`animations` | 其余 Prefab、音频、动画及控制器 | 各 3 |
| `images` | 图片 | 2 |

每类 `count` 为已盘点总数，`samples` 为工程相对路径，空时省略。超出样例数或单条路径超过 384 字节时省略对应样例并标记该类 `truncated`，计数继续。

同层优先扫描 Windows、StreamingAssets 等页面和媒体目录，同优先级按名称排序。最多处理 50,000 个目录项、32 层子目录。超限标记 `scan_truncated`，单个目录超过剩余预算时舍弃该目录无序的部分结果。`read_errors` 记录读取异常次数，`skipped_links` 记录跳过的链接或特殊项数。

先按需求将实际页面、节点、原视频和加载方式对应起来，复用已有美术，再验证运行实例和播放帧。盘点仅提供线索。旧版没有该字段或扫描受限时，只读补查工程文件和可访问的 MCP 实例，记录限制。空工程不会因缺少美术新增阻塞。

## 多目标构建示例

```json
{
  "project_root": "F:/Exhibits/SpaceButton",
  "cli_path": "F:/Tools/MyriadBox/myriad.exe",
  "target": "all",
  "output_dir": "F:/Exhibits/SpaceButton/artifacts/final",
  "core_path": "F:/Tools/MyriadBox/core",
  "launcher_path": "F:/Tools/MyriadBox/MyriadBox.exe",
  "iodevice_root": "O:/DevModules/IODevice/IODevice/Binaries/Android/Release"
}
```

Android Debug 验证链：

```text
exhibit.web.build(target=android-arm64, android_webview_debug=true)
→ exhibit.web.apk.verify
→ exhibit.web.android.install
→ exhibit.web.android.launch
→ exhibit.web.android.cdp
→ exhibit.web.android.logs
```

Release APK 必须重新构建且不设置 `android_webview_debug`。
