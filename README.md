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

## Docker Compose 部署（Linux 服务器）

### 1. 前置条件
- 服务器已安装 Docker 和 Docker Compose（`docker compose` 或 `docker-compose`）

### 2. 通过 `.env` 配置参数（不在 compose 里硬编码）
先复制模板：
```bash
cp .env.example .env
```

然后编辑 `.env`，至少修改以下字段：
- `WEBDAV_USER`
- `WEBDAV_PASS`
- `HOST_MEDIA_DIR`（服务器真实媒体目录）

常用字段说明：
- `HOST_PORT`：映射到宿主机的端口（默认 `5244`）
- `HOST_MEDIA_ACCESS_MODE`：`ro` 或 `rw`
- `WEBDAV_ROOT`：容器内目录（默认 `/data`，通常不改）
- `WEBDAV_ENABLE_DELETE`：是否允许 DELETE（默认 `false`）

如果要启用删除，建议同时设置：
1. `WEBDAV_ENABLE_DELETE=true`
2. `HOST_MEDIA_ACCESS_MODE=rw`

### 3. 启动
```bash
docker compose up -d --build
```
如果服务器只支持旧命令，请用：
```bash
docker-compose up -d --build
```

### 4. 查看日志
```bash
docker compose logs -f davrelay
```
或：
```bash
docker-compose logs -f davrelay
```

### 5. 停止
```bash
docker compose down
```
或：
```bash
docker-compose down
```

### 6. 联通性验证
```bash
curl -i -u admin:change-me -X PROPFIND -H 'Depth: 1' http://127.0.0.1:5244/dav/
```
预期：`207 Multi-Status`。
