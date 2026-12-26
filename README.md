# HiMind Agent 行业与项目扩展

这里维护展馆小程序、展项、AndX 与行业工具。展馆参数、平台契约、内网分发细节和验收证据归本仓。可跨行业复用的工具、方法及专家归 [通用扩展源](https://github.com/MrBaoquan/himind-ext-core)。

开发时由本仓引用通用源，在 Agent 中复用已激活并满足版本要求的依赖。更新微信通用步骤或展项共享阶段后，从通用源运行 `node tools/align-workflows.mjs` 检查差异。确认变更后加 `--write` 更新派生内容，并分别构建受影响的工作流。

## 本仓扩展

| 扩展 | 类型 | 稳定 ID | 说明 |
| --- | --- | --- | --- |
| 展馆预约小程序上传 | workflow | `com.himind.workflow.wx-venue-upload` | 展馆预约小程序：选展馆与环境构建、冻结候选、上传微信体验版 |
| UPM 包开发规范 | skill | `com.himind.skill.upm-package-development` | Unity UPM 包的结构、程序集、测试与内网发布规范；UNIHper 作为软依赖补充 |
| 展项开发工具 | plugin | `com.himind.exhibit-development-tools` | 解析脚本、校验规格、检查 Unity/H5 与体验门禁、构建内容包并生成证据清单 |
| [展项 SVN 诊断](plugins/exhibit-svn-support/README.md) | plugin | `com.himind.exhibit-svn-support` | 仅工作台分发。核对修订与通知，生成答复草稿和个人待办跟进材料 |
| 展项开发助手 | skill | `com.himind.skill.exhibit-development` | 把脚本转成可追踪规格，并按 UNIHPer 约束完成开发与证据同步 |
| 展项开发 | workflow | `com.himind.workflow.exhibit-development` | 脚本导入、规格确认、UNIHPer 开发、证据上传与人工验收 |
| 展项 Web 开发助手 | skill | `com.himind.skill.exhibit-web-development` | MyriadBox H5、Provider、体验门禁、Candidate 与证据规则 |
| 展项体验方向 | skill | `com.himind.skill.exhibit-experience-direction` | H5 展项去 AI 味文案、稳定转场、持续动态、性能与体验验收 |
| 展项 Web 开发 | workflow | `com.himind.workflow.exhibit-web-development` | H5 实现、体验门禁、多目标构建、WebBridge 冒烟与证据回读 |
| krpano 全景项目助手 | skill | `com.himind.skill.krpano-tour-assistant` | pano CLI 建项目、切片同步、热点编辑、本地预览与打包发布 |

| AndX 定制页工具 | plugin | `com.himind.andx-custom-page-tools` | 静态 H5 校验、AndX 打包、真实 Bridge 测试与安全 Profile 预览部署 |
| AndX 定制页开发助手 | skill | `com.himind.skill.andx-custom-page-development` | 复用 MyriadBox Web 或任意静态产物开发、测试和交付 Interaction Bridge 定制页 |
| AndX 定制页交付 | workflow | `com.himind.workflow.andx-custom-page-delivery` | 规格、开发、Bridge 测试、候选包、预览、审批、激活、二维码与证据验收 |
| AndX 跨平台接入助手 | skill | `com.himind.skill.andx-platform-integration` | 识别 Unity/UNIHper、H5/MyriadBox 接入路径，路由定制页，并按契约、构建和实测证据验收；UE/WebGL/Hub 按能力检查缺口 |
| Unity 中英文切换接入助手 | skill | `com.himind.skill.unity-cn-en-localization` | 维护 Unity 工程中英文资源与本地化约定。 |

## 在 Agent 里安装

1. 打开「能力 → 来源管理」，添加 GitHub 来源 `MrBaoquan/andcrane-ext-internal`；
2. 在「能力 → 市场」里安装工作流，或在「工作流」里直接启动。

来源带 `.himind/catalog.json`，Agent 可以据此检查更新；本仓发布带 RSA-PSS/SHA-256
签名，安装时会验签。

### 本地工作副本

在 Agent 的扩展工作区选择本地仓库。源码入口为 `extensions.json`。选中项目构建后，已验证并启用的开发版即可使用。以构建回执、运行目录和实际版本为准。分发索引 `.himind/catalog.json` 只表示可分发制品。

- 展馆流程共享通用小程序交付步骤，保留独立连接器、渠道触发、环境输入和上传审批。
- Unity 与 Web 共享脚本、规格和证据规范，分别保留平台运行时、测试和交付要求。H5 体验方向负责实现细节，现场交互、复位与验收沿用通用方法。
- AndX 平台接入负责确定接入路径。定制页开发与交付负责 Bridge 验证、候选、审批和证据。
- UPM 的内网发布细节见 [内部仓库说明](skills/upm-package-development/references/internal-registry.md)。Unity 本地化与 krpano 归行业工具组，继续使用当前 ID。

## 发布

发布由仓库维护者在本机执行，不依赖 GitHub Actions。工作流会先经 `himind-agent`
编译、测试、确认，产出不可变制品与扩展锁，再签名、创建 Release 并更新市场索引：

```powershell
$env:HIMIND_EXTENSION_SIGNING_KEY_ID = 'himind-production-2026'
$env:HIMIND_EXTENSION_SIGNING_PRIVATE_KEY_PATH = "$env:LOCALAPPDATA\HiMind\signing\private\himind-production-2026.key.pem"

./tools/release/publish-extension.ps1 `
  -Kind workflow `
  -ExtensionPath workflows/wx-venue-upload `
  -Repository MrBaoquan/andcrane-ext-internal `
  -AgentExecutable F:\WebProjects\项目看板\himind-agent\target\release\himind-agent.exe `
  -AgentProfile development
```

`HIMIND_EXTENSION_SIGNING_*` 是发布脚本这一组变量，和 Agent 运行时的
`HIMIND_SIGNING_*` 无关；用来上传 Release 的 GitHub App 私钥
（`*.private-key.pem`）不是签名密钥，用它签出来的清单装不上。

发布前必须先把提交推到 `origin/main`：发布清单里的源码提交与 Release 目标提交都取自
`HEAD`，远端取不到就会被拒绝。发布脚本同时执行 `go test ./...` 与仓库自检，扩展仓
不自洽时不会产生 Release。

发布链路要求 `himind-extensions` 检出在同级目录（`../himind-extensions`），命名、
校验、打包与索引逻辑全部复用官方仓的同一份实现，见 [tools/README.md](tools/README.md)。


