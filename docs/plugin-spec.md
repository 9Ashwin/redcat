# redcat Plugin Specification v1

> 状态：**Draft 0.1** · 2026-12-18
>
> 这是规范性文本；设计动机和取舍见 [design.md](design.md) §5.3–5.6。0.3 才会实现。`apiVersion` 为 1 的最终文本以 0.3 发布时为准。

本规范只定义一个东西：**外部数据源插件**怎样被打包、安装、启动，和宿主交换 JSON，以及宿主必须怎样验证它。它刻意很小——先把一个数据源做对，再谈 UI 和后台任务。

关键词 MUST / MUST NOT / SHOULD / MAY 按 RFC 2119 理解。数据格式以 [spec/v1/plugin.schema.json](../spec/v1/plugin.schema.json) 与 [spec/v1/item.schema.json](../spec/v1/item.schema.json) 为准（JSON Schema Draft 2020-12，UTF-8 JSON）。

## 1. 包与 id

一个插件就是一个目录：

```text
my-plugin/
  plugin.json
  schemas/rss.schema.json
  rss-plugin                # 可执行文件（entry 指向它）
```

- 包根 **MUST** 有 `plugin.json`；`entry` **MUST** 是包内相对路径，宿主 **MUST** 拒绝绝对路径、包含 `..` 的路径和逃出包根的符号链接。
- 宿主不执行任何安装脚本；插件包 **MUST NOT** 依赖 `postinstall` 之类的东西。
- 插件 `id`：1–64 个字符，`[a-z0-9._-]`，首尾为字母或数字；推荐反向域名风格，如 `dev.example.rss`。`id` 在已安装插件里必须唯一。
- `version` **MUST** 是 SemVer 2.0.0（如 `0.1.0`）。
- 每个插件的数据放在宿主分配的插件私有目录里；**MUST NOT** 假设当前目录或某个固定路径可用（`dataDir` 由 `initialize` 给出，cwd 也是这个目录）。

## 2. `plugin.json`

必填：`schemaVersion`、`id`、`name`、`version`、`host`、`apiVersion`、`entry`、`contributes`。
可选：`description`、`license`（SPDX 标识）、`repository`、`capabilities`。

```jsonc
{
  "schemaVersion": 1,
  "id": "dev.example.rss",
  "name": "RSS 订阅",
  "version": "0.1.0",
  "description": "把 RSS / Atom 订阅接入信息流",
  "license": "MIT",
  "repository": "https://github.com/example/redcat-rss",
  "host": ">=0.3.0 <1.0.0",
  "apiVersion": 1,
  "entry": "./rss-plugin",
  "capabilities": ["http:fetch", "storage:own"],
  "contributes": {
    "sources": [
      {
        "id": "rss",
        "title": "RSS 订阅",
        "configSchema": "./schemas/rss.schema.json"
      }
    ],
    "actions": [{ "id": "refresh", "title": "刷新" }]
  }
}
```

- `schemaVersion` 固定为 `1`：它描述 manifest 的形状。`apiVersion` 固定为 `1`：它描述下面的线协议。两者都只在破坏性变更时升级。
- `host` 是宿主 SemVer 的约束（空白分隔的比较符 `>=`、`>`、`<=`、`<`、`=`；缺省视为不限）。宿主不满足就报 `incompatible_host`，**MUST NOT** 启动。
- `contributes.sources[]`：`id`、`title` 必填；`id` 是 `[a-z][a-z0-9-]{0,31}`，插件内唯一；`title` ≤60 字符；`configSchema` 是包内 JSON Schema（根为 `object`），宿主用它生成设置表单并校验 `query`。可选：`description`。
- `contributes.actions[]`：`id`、`title` 必填，可选 `description`。动作 id 在同一插件里唯一。
- `contributes` 至少要有一项贡献；当前最多 16 个 source、32 个 action（schema 里的上限；宿主不得悄悄提高）。
- `capabilities` 是闭集，v1 只有：`http:fetch`、`storage:own`、`notifications:show`。未声明的能力对应调用会被宿主拒绝（§5）。
- **strict manifest**：任何未在此列出的字段 **MUST** 被宿主拒绝并报出 JSON Pointer。新增可选字段属于 v1 的兼容扩展；改变必填字段属于 v2。

## 3. 进程与传输

- 宿主把 `entry` 作为子进程拉起：stdin/stdout 是协议通道，stderr 是纯文本日志。
- 协议是 **JSON-RPC 2.0**，UTF-8，**一行一个 JSON 值**（换行分隔），不使用 `Content-Length` 头。stdout **MUST NOT** 出现日志、Banner、颜色控制符或非 JSON 内容；一行内 **MUST NOT** 有未转义换行。
- v1 不支持 JSON-RPC 批量数组。`id` 可以是数字或字符串；回应必须带相同 `id`。宿主可以在同一个插件上复用 id，但插件 **MUST** 按 id 配对响应。
- 宿主默认上限：单条消息 4 MiB，单次 `source.query` 最多返回 100 条，`initialize` 超时 10 秒，其它请求默认超时 30 秒（实现可以更严；超时时间是实现细节，不写死在插件里）。
- 标准 JSON-RPC 错误码：`-32700` 解析失败、`-32600` 非法请求、`-32601` 方法不存在、`-32602` 参数非法、`-32603` 内部错误。业务错误用 `-32000..-32099`。插件 **SHOULD** 在 `error.data.code` 放一个稳定的 ASCII 字符串（如 `bad_feed_url`），供宿主显示；**MUST NOT** 让宿主依赖 `message` 文本判断错误。
- stdout 被关闭（EOF）时插件 **MUST** 在 2 秒内退出；宿主也应先发 `shutdown` 再等待，超时后 kill。

## 4. 方法

宿主 → 插件只有四个方法：

### 4.1 `initialize`

```json
{"jsonrpc":"2.0","id":1,"method":"initialize",
 "params":{"protocol":1,"hostVersion":"0.3.0","locale":"zh-CN","dataDir":"/…/plugin-data/dev.example.rss"}}
```

- 第一个请求；在此之前 **MUST NOT** 调用其它方法。
- `protocol` = 1；`hostVersion` = 宿主 SemVer；`locale` = BCP 47 提示（插件可以忽略）；`dataDir` = 可写目录。
- 结果：`{}`（成功）。需要初始化失败就返回 JSON-RPC error，宿主把插件标为 failed。宿主 **MUST NOT** 把没有成功握手的插件列入可选数据源。

### 4.2 `source.query`

```json
{"jsonrpc":"2.0","id":2,"method":"source.query",
 "params":{"source":"rss","query":{"feed":"https://…/feed.xml"},"cursor":null,"limit":30}}
```

- `source` 是 manifest 里的 source id；`query` 是宿主按该 source 的 `configSchema` 校验后的对象；`cursor` 是不透明的字符串或 `null`；`limit` 是建议上限（1..100）。
- 结果：`{"items":[Item…],"nextCursor":"opaque"}`。`nextCursor` 缺省或为 `null` 表示没有下一页。插件 **MUST** 保证本次 `items` 长度 ≤ `limit`，并保证同源内 `Item.id` 稳定。
- `Query` 对象的具体字段由插件的 `configSchema` 决定，宿主不解释它。宿主只负责表单与校验。
- 插件返回错误时，宿主只让对应的 Block 显示可重试错误，不得影响其它 Block、其它插件或窗口。

### 4.3 `action.invoke`

```json
{"jsonrpc":"2.0","id":3,"method":"action.invoke",
 "params":{"action":"refresh","itemId":"owner/repo","payload":{}}}
```

- `action` 是 manifest 的 action id；`itemId` 和 `payload` 可选；`payload` 是该动作自己的 JSON。
- 结果：`{"ok":true,"message":"已刷新"}`；`message` 是给用户看的一句纯文本（≤200 字符）。动作产生的 UI 效果只有这个 toast 和宿主随后重新查询；插件不能直接改 UI。
- 写操作（例如收藏、发起网络 POST）**MUST** 由用户点击触发，不能在 `source.query` 里偷偷做。

### 4.4 `shutdown`

宿主发 `{"jsonrpc":"2.0","id":N,"method":"shutdown","params":{}}`。插件 **MUST** 返回 `null` 并在 2 秒内退出（exit code 0）。宿主以后不再发其它请求。

## 5. 宿主能力（插件 → 宿主）

插件可以在同一通道上向宿主发请求；宿主 **MUST** 用下面的能力门逐一校验（deny by default）。未声明 / 未授予能力时，返回 JSON-RPC error。

| 方法 | 参数 | 结果 | 能力 |
|---|---|---|---|
| `host.log` | `{level:"debug"\|"info"\|"warn"\|"error", message}` | `{ok:true}` | 无 |
| `host.storage.get` | `{key}` | `{value?: JSON}` | `storage:own` |
| `host.storage.set` | `{key, value}` | `{ok:true}` | `storage:own` |
| `host.http.fetch` | `{method?, url, headers?, body?}` | `{status, headers, body}` | `http:fetch` |
| `host.notify` | `{title, body}` | `{ok:true}` | `notifications:show` |

- 所有方法的 params 是严格的：未知字段 → `-32602`。
- `host.storage.*` 只读写 **这个插件自己的** 命名空间；`key` ≤128 字符，`value` 是任意 JSON（<256 KiB）。宿主负责落盘与并发。
- `host.http.fetch` 只接受 `http`/`https` URL；宿主对域名、响应体大小（默认 2 MiB）与超时做限制，并可对未在本次配置里出现过的域向用户确认。`body` 是文本，二进制不支持（v1）。
- `host.notify` 发送系统通知；同样的调用宿主可以节流或去重。`host.log` 写到该插件的日志文件。
- 插件进程自身仍以用户权限运行。能力清单是**告知与宿主 API 的闸**，不是 OS 沙箱：**它挡不住恶意插件直接 fopen/socket**。要运行不可信代码，得用 OS 级沙箱或 WASM，那是 v1 之外的事。

## 6. Item（统一条目信封）

`source.query` 返回的每个元素 **MUST** 通过 `item.schema.json`。

| 字段 | 必填 | 说明 |
|---|---|---|
| `id` | 是 | 同源内稳定、唯一；≤256 字符。宿主把它和 source id 组合成全局键 |
| `url` | 是 | `http://` 或 `https://`，用于「打开」 |
| `title` | 是 | 纯文本，1–300 字符 |
| `summary` | | 纯文本，≤1000 字符；不允许 HTML |
| `images[]` | | 最多 8 个 `{url, alt?, width?, height?}`；宽高能让瀑布流不抖 |
| `author` | | `{name?, handle?, avatarUrl?}` |
| `tags[]` | | 最多 10 个，每个 ≤32 字符 |
| `stats[]` | | 最多 6 个 `{key?, label, value, unit?}`，value 为数字 |
| `createdAt` / `updatedAt` | | RFC 3339 |
| `actions[]` | | 本插件 action id 的数组；宿主据此显示条目按钮 |
| `extra` | | 任何 JSON 对象，只给本插件/未来版本用；宿主不展示 |

- 宿主 **MUST** 忽略它不认识的顶层字段。
- 宿主 **SHOULD** 在展示前做长度截断与 URL 校验；它 **MUST NOT** 执行 Item 里的 HTML/脚本。图片走宿主代理。
- 宿主对 `source.query` 的结果负责排序、去重（按 `source:id`）与本地缓存；插件不需要持久化历史。返回顺序是展示建议，宿主可以按时间/反馈重排。

## 7. 失败、状态与同意

- 宿主在运行前 **MUST** 校验 manifest Schema、`host` 范围、`apiVersion`、入口路径与必需文件；校验失败不得执行 `entry`。
- 安装/启用是明确的用户动作；宿主 **MUST** 展示 name、version、来源（本地目录 / 仓库 URL）、声明的能力与「这是可信代码」的提醒，用户同意后才启动。能力、入口或内容 hash 变化时 **MUST** 重新同意（consent 指纹）。
- 进程状态至少：`disabled | installed | failed(reason) | running`。握手失败、崩溃、超时都要有原因；**MUST NOT** 连带让其它插件或宿主退出。
- 宿主失败处理：查询超时 → 该 Block 可重试；连续崩溃达到阈值 → 标记 `failed` 并停止自动重启；uninstall/disable → 先 shutdown、再 kill。
- 宿主 **MUST** 把每次安装的 version、内容 hash、同意指纹记进本地 lockfile；升级是显式动作（手动确认），不做代码插件的静默自动更新。

## 8. 版本与兼容

- `schemaVersion`/`apiVersion` 现在是 1。宿主拒绝未知值：`unsupported_api` / `invalid_manifest`。
- v1 只做追加式演化：新字段可选、新方法先以 `host.*` 名字加、新错误带 `data.code`。删字段、改语义、改必填 → 下一個 `apiVersion`。
- 宿主 **MUST** 回报实际版本（`initialize.hostVersion`），插件可用 `<host>` 范围声明兼容性；**SHOULD** 用运行时 method-not-found 做能力探测，而不是依赖版本号猜。
- 规范文本升版：`spec/v1` 内修改是澄清；行为变更写 CHANGELOG 并给至少一个 minor 的弃用期。

## 9. v1 不做

UI 组件或 slot、后台 job/定时器、插件依赖、插件之间的调用/服务注入、市场/评分、自动更新代码插件、任意 HTML。宿主 UI 只由 Item 信封与宿主自己的组件构成。

## 10. 工具与一致性（0.3 的验收）

- **单一真源**：`spec/v1/*.schema.json` → 生成 Go 类型、文档与 `redcat plugin check` 的校验。类型不手抄两份。
- **CLI**：`redcat plugin init --template source`、`redcat plugin check <dir>`、`redcat plugin dev <dir>`、`redcat plugin test <dir>`。
- **SDK**：`pkg/pluginapi` 提供 wire 类型与最小的 stdio JSON-RPC 服务端（Go）；其它语言照本规范实现即可，不要求任何 Go 依赖。
- **一致性用例**（宿主与插件都必须过）：握手成功；空结果（`nextCursor` 缺省/null）；两页分页且 id 稳定；非法 query → `-32602`；未知 method → `-32601`；缺能力 → capability error；超时/崩溃不影响其它 Block；disable 后进程消失；`shutdown` 后 2 秒内 exit 0。
- 没有过这些用例的插件，0.3 的 README 里不叫「支持」。
