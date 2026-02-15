## 开发计划：Go 实现最小可用 WebDAV 本地文件代理服务器

### Summary
目标是开发一个可在局域网运行的轻量 WebDAV 服务端，将单个本地目录映射到 `/dav`，供 DAVPlayer 访问与播放视频。  
成功标准是 DAVPlayer 可完成目录浏览、视频流播放（含 Range）、可选删除（默认禁用）、基础认证通过。

### 公开接口与配置（决策已锁定）
1. HTTP 基础信息  
`Base URL`: `http://<host>:<port>/dav`  
`Auth`: HTTP Basic（固定用户名密码）

2. 支持的方法（第一版）  
`PROPFIND`（仅 `Depth: 1`）  
`GET`（支持 `Range`）  
`HEAD`（与 GET 同元数据，不返回 body）  
`DELETE`（默认关闭，显式开启）

3. 配置项（命令行参数或环境变量）
`--listen` / `WEBDAV_LISTEN`，默认 `0.0.0.0:5244`  
`--root` / `WEBDAV_ROOT`，必填，本地根目录  
`--mount` / `WEBDAV_MOUNT`，默认 `/dav`  
`--user` / `WEBDAV_USER`，必填  
`--pass` / `WEBDAV_PASS`，必填  
`--enable-delete` / `WEBDAV_ENABLE_DELETE`，默认 `false`  
`--read-timeout`、`--write-timeout`，默认 `30s`、`300s`

4. 错误码约定
未认证：`401` + `WWW-Authenticate: Basic realm="WebDAV"`  
路径越界：`403`  
不存在：`404`  
方法不支持：`405`  
PROPFIND 成功：`207 Multi-Status`  
DELETE 禁用：`403`

### 实现方案（可直接照做）
1. 项目结构
`cmd/webdav-proxy/main.go`（参数解析与启动）  
`internal/config/config.go`（配置加载与校验）  
`internal/http/router.go`（路由与中间件）  
`internal/http/auth.go`（Basic Auth）  
`internal/http/handlers_propfind.go`  
`internal/http/handlers_get_head.go`  
`internal/http/handlers_delete.go`  
`internal/fs/pathmap.go`（路径归一化与越界防护）  
`internal/xml/multistatus.go`（207 XML 输出）

2. 路由与中间件
所有 `/dav` 下请求先经过认证中间件。  
路由只接收 `/dav` 和 `/dav/*`。  
先做 URL decode，再做 clean，再做根目录越界校验，禁止 `..` 逃逸。  
目录请求统一规范为带 `/` 的 href 输出。

3. PROPFIND 处理
仅接受 `Depth: 1`（其它值返回 `400` 或降级为 `1`，固定一种并写入文档，建议严格 `400`）。  
读取目标目录直属子项，按名字排序返回稳定结果。  
返回 XML 字段至少包含：`href`、`displayname`、`getlastmodified`、`getcontentlength`、`resourcetype`。  
目录项 `href` 末尾带 `/`，文件项不带 `/`。  
响应头含 `Content-Type: application/xml; charset=utf-8`。

4. GET/HEAD 处理（视频播放关键）
文件支持 `Range: bytes=...`，返回 `206`、`Content-Range`、`Accept-Ranges: bytes`。  
不带 Range 时返回 `200` 全量。  
HEAD 复用 GET 的头计算逻辑但不写 body。  
目录上的 GET/HEAD 返回 `405`。  
MIME 优先按扩展名判定，未知用 `application/octet-stream`。

5. DELETE 处理
`enable-delete=false` 时直接 `403`。  
开启后支持删除文件与空目录（目录递归删除先不做，避免误删）。  
删除成功返回 `204 No Content`。  
删除失败按 errno 映射为 `404/403/500`。

6. 日志与可观测性
记录：方法、路径、状态码、耗时、Range 命中、客户端 IP。  
认证失败与路径越界单独打安全日志。  
不打印明文密码与完整 `Authorization`。

7. 本地运行与联调
示例：  
`WEBDAV_ROOT=/Volumes/media WEBDAV_USER=admin WEBDAV_PASS=667265 go run ./cmd/webdav-proxy --listen 0.0.0.0:5244`  
DAVPlayer 配置：`host=<机器IP> port=5244 path=/dav username=admin password=667265`。  
先用 curl 验证 PROPFIND，再用播放器验证浏览和播放。

### 测试计划与场景
1. 单元测试
`pathmap`：路径 decode、clean、越界拦截、`/dav` 与 `/dav/` 一致性。  
`auth`：正确/错误凭据、无认证头。  
`range`：单区间、越界区间、无效区间。  
`propfind xml`：目录尾斜杠、文件长度、日期格式、排序稳定性。

2. 集成测试（httptest）
`PROPFIND /dav` 返回 `207` 且含子项。  
`GET` 普通下载返回 `200`。  
`GET` 带 Range 返回 `206` 且 body 长度正确。  
`HEAD` 返回头正确且空 body。  
`DELETE` 在关闭开关时返回 `403`，开启后返回 `204`。

3. 手工验收
DAVPlayer 能显示目录列表。  
点击 mp4/mkv 可流式播放并可拖动进度（Range 生效）。  
默认删除失败（符合禁删策略），开启后删除成功。

### 验收标准
服务稳定运行 30 分钟以上，无 panic。  
DAVPlayer 核心流程全部可用：浏览、播放、快进。  
安全基线满足：认证必需、路径不越界、默认禁删。

### 假设与默认值
已锁定 Go 实现。  
已锁定最小协议集，不实现 PUT/MKCOL/MOVE/COPY/LOCK。  
已锁定单根目录映射到 `/dav`。  
已锁定固定账号密码 Basic Auth。  
已锁定 DELETE 默认禁用，可通过开关启用。  
默认 HTTP（不启用 HTTPS），适配当前局域网使用场景。
