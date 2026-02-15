# DAVRelayServer

最小可用的 Go WebDAV 本地文件代理服务。

## 功能范围（第一版）
- 挂载单个本地目录到 `/dav`
- HTTP Basic 认证（固定用户名密码）
- 支持方法：`PROPFIND`（仅 `Depth: 1`）、`GET`（支持单区间 Range）、`HEAD`、`DELETE`（默认禁用）

## 启动

### 1. 环境要求
- Go 1.22+

### 2. 必填配置
- `WEBDAV_ROOT`：本地根目录
- `WEBDAV_USER`：用户名
- `WEBDAV_PASS`：密码

### 3. 可选配置
- `WEBDAV_LISTEN`：监听地址，默认 `0.0.0.0:5244`
- `WEBDAV_MOUNT`：挂载路径，默认 `/dav`
- `WEBDAV_ENABLE_DELETE`：是否启用 DELETE，默认 `false`
- `WEBDAV_READ_TIMEOUT`：默认 `30s`
- `WEBDAV_WRITE_TIMEOUT`：默认 `300s`

### 4. 启动示例
```bash
WEBDAV_ROOT=/Volumes/media \
WEBDAV_USER=admin \
WEBDAV_PASS=667265 \
go run ./cmd/webdav-proxy --listen 0.0.0.0:5244
```

## 本地验证（curl）

### 1. PROPFIND（目录浏览）
```bash
curl -i -u admin:667265 -X PROPFIND \
  -H 'Depth: 1' \
  http://127.0.0.1:5244/dav/
```
预期：`207 Multi-Status`，返回 XML 列表。

### 2. GET 全量读取
```bash
curl -i -u admin:667265 \
  http://127.0.0.1:5244/dav/video.mp4 -o /tmp/video.mp4
```
预期：`200 OK`。

### 3. GET Range（流式播放关键）
```bash
curl -i -u admin:667265 \
  -H 'Range: bytes=0-1023' \
  http://127.0.0.1:5244/dav/video.mp4 -o /tmp/video.part
```
预期：`206 Partial Content`，包含 `Content-Range`。

### 4. HEAD
```bash
curl -I -u admin:667265 \
  http://127.0.0.1:5244/dav/video.mp4
```
预期：`200 OK`，有 `Content-Length`，无 body。

### 5. DELETE（默认关闭）
```bash
curl -i -u admin:667265 -X DELETE \
  http://127.0.0.1:5244/dav/video.mp4
```
预期：默认 `403 Forbidden`。

启用删除后：
```bash
WEBDAV_ENABLE_DELETE=true \
WEBDAV_ROOT=/Volumes/media \
WEBDAV_USER=admin \
WEBDAV_PASS=667265 \
go run ./cmd/webdav-proxy
```
删除成功预期：`204 No Content`。

## DAVPlayer 配置
- `host`: 你的机器局域网 IP（例如 `192.168.1.20`）
- `port`: `5244`
- `path`: `/dav`
- `username`: `admin`
- `password`: `667265`

## 错误码约定
- 未认证：`401` + `WWW-Authenticate: Basic realm="WebDAV"`
- 路径越界：`403`
- 不存在：`404`
- 方法不支持：`405`
- PROPFIND 成功：`207`
- DELETE 禁用：`403`

## 测试
```bash
go test ./...
```
