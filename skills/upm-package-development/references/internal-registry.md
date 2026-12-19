# 项目内网发布与接入

仅限已确认的内网项目和用户授权的发布目标。

### 10.2 发布到内网 registry

发布目标固定为内网 Verdaccio：`http://upm.andcrane.com:4873`。

发布前必须满足：

1. `package.json.version` = `CHANGELOG.md` 顶部版本 = Git tag（`v<x.y.z>`），三者一致。
2. 已通过引擎编译门禁与 EditMode / PlayMode 测试。
3. `.meta` 完整性检查通过（无缺失、无孤儿、`~` 目录自身无 `.meta`、`Samples~` 内部资源带 `.meta`）。
4. 包内不含密钥、凭据、绝对本机路径、`obj/`、`bin/` 与构建产物。
5. 已发布版本不得覆盖，也不得同版本替换；内容变了就提版本。
6. 新包（含改名后的包）在 registry 上必须真的存在该名字与版本。只改 `package.json` 的 `name` / `version` 而不发布，不产生新包，`changelogUrl` 会指向 404，消费端也装不到。

发布步骤：

```bash
# 包根目录；registry 也可写在仓库 .npmrc
npm config set registry http://upm.andcrane.com:4873
npm adduser --registry http://upm.andcrane.com:4873

# 先核对即将打进 tarball 的文件清单，确认没有多余或缺失
npm pack --dry-run

# 发布
npm publish --registry http://upm.andcrane.com:4873
```

发布后不要只看 registry 上出现了条目就收工，必须用干净工程按 scoped registry 方式安装一次并跑通冒烟。改名/换名的包还要确认旧名与新名在 registry 上的并存关系符合预期。

### 10.3 内网 registry 的已知约束

1. registry 必须实现 npm 协议的 `/-/v1/search` 或 `/-/all` 端点，否则 Package Manager 搜索不可用。Verdaccio 满足该要求。
2. Unity **不支持** npm 的 `@scope/name` 命名空间写法；作用域靠消费端 `scopes` 前缀匹配实现。
3. 内网用 `http://` 可以工作（Unity 官方配置示例即以 `http://localhost:4873` 演示），但 Package Manager 会提示非安全连接。条件允许时应为 registry 配 HTTPS。
4. 元数据与 tarball 不在同一服务器时，认证配置需要 `alwaysAuth = true`。

### 10.4 消费端接入

项目 `Packages/manifest.json`：

```json
{
  "scopedRegistries": [
    {
      "name": "andcrane",
      "url": "http://upm.andcrane.com:4873",
      "scopes": ["com.parful", "com.software"]
    }
  ],
  "dependencies": {
    "com.parful.example": "1.0.0"
  }
}
```

需要认证时，在用户级 `.upmconfig.toml` 中配置：

```toml
[npmAuth."http://upm.andcrane.com:4873"]
token = "<AUTH TOKEN>"
```

`scopes` 决定哪些包名走该 registry；前缀不在 `scopes` 内时，Package Manager 会转去 Unity 官方源查找并失败（报「找不到包」而不是「未授权」，容易误判）。消费端按**实际用到的包名前缀**补全 `scopes`，不要照抄示例：内网现存前缀有 `com.parful`、`com.software`、`com.szkt`、`com.andcrane`。
