# 部署指南

## 环境要求

- Go 1.22 或更高版本（源码编译时）
- 或直接使用预编译的二进制文件 / Docker 镜像
- 操作系统：Linux / macOS / Windows

---

## 方式一：二进制部署（推荐生产环境）

### 1. 下载二进制

使用当前项目自行编译或准备你自己的预编译二进制文件。

### 2. 准备配置文件

创建 `config/prod.yml`：

```yaml
env: prod

http:
  host: 0.0.0.0
  port: 8000

security:
  jwt:
    key: ""

log:
  log_level: info
  log_file_name: ./storage/logs/server.log
```

> **安全提示**：生产环境通过环境变量 `API_NAV_SECURITY_JWT_KEY` 注入强随机 JWT 密钥。应用在生产环境下会校验该值并拒绝使用内置默认值启动。

### 3. 启动服务

```bash
chmod +x api-nav
export API_NAV_SECURITY_JWT_KEY="replace-with-a-strong-random-secret"

./api-nav -conf config/prod.yml
```

首次启动会自动创建 SQLite 数据库文件（默认位于 `storage/api-nav.db`）及表结构。

### 4. 使用 systemd 守护（Linux）

创建 `/etc/systemd/system/api-nav.service`：

```ini
[Unit]
Description=API Nav Service
After=network.target

[Service]
Type=simple
User=www-data
WorkingDirectory=/opt/api-nav
Environment=API_NAV_SECURITY_JWT_KEY=replace-with-a-strong-random-secret
ExecStart=/opt/api-nav/api-nav -conf config/prod.yml
Restart=on-failure
RestartSec=5

[Install]
WantedBy=multi-user.target
```

启用并启动：

```bash
sudo systemctl daemon-reload
sudo systemctl enable api-nav
sudo systemctl start api-nav
```

---

## 方式二：源码编译部署

```bash
git clone <your-repository-url>
cd <your-project-directory>

# 安装依赖
go mod tidy

# 编译
go build -o ./bin/api-nav ./cmd/server

# 启动
export API_NAV_SECURITY_JWT_KEY="replace-with-a-strong-random-secret"

./bin/api-nav -conf=config/prod.yml
```

---

## 方式三：Docker 部署

### 使用你的镜像

```bash
docker run -d \
  --name api-nav \
  --restart always \
  -p 8000:8000 \
  -v $(pwd)/data/storage:/data/app/storage \
  your-image:latest
```

### 使用 Docker Compose

```yaml
version: "3.8"

services:
  api-nav:
    image: your-image:latest
    container_name: api-nav
    restart: always
    ports:
      - "8000:8000"
    volumes:
      - ./data/storage:/data/app/storage
    environment:
      - TZ=Asia/Shanghai
```

启动：

```bash
docker-compose up -d
```

### 本地构建 Docker 镜像

```bash
make docker
```

---

## Nginx 反向代理（推荐）

```nginx
server {
    listen 80;
    server_name your-domain.com;
    return 301 https://$server_name$request_uri;
}

server {
    listen 443 ssl http2;
    server_name your-domain.com;

    ssl_certificate /path/to/cert.pem;
    ssl_certificate_key /path/to/key.pem;

    location / {
        proxy_pass http://127.0.0.1:8000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
        proxy_set_header X-Forwarded-For $proxy_add_x_forwarded_for;
        proxy_set_header X-Forwarded-Proto $scheme;
    }
}
```

---

## 数据备份

SQLite 数据库为单文件，直接备份即可：

```bash
# 热备份（SQLite 支持读取时备份）
cp storage/api-nav.db backup/api-nav-$(date +%Y%m%d).db
```

建议配合 `cron` 每日自动备份数据库文件。

---

## 常见问题

### 1. 端口被占用

```bash
# 查找占用 8000 端口的进程
lsof -i :8000
# 或修改配置文件中的 http.addr 为其他端口
```

### 2. 权限不足

确保运行用户对 `storage/` 目录有读写权限：

```bash
chmod -R 755 storage/
```

### 3. 模板修改后不生效

本项目使用 Go `embed.FS` 打包模板，**修改模板后必须重新编译**。

### 4. 如何修改默认管理员密码

登录后台后，点击右上角头像 → "修改密码"，或直接在数据库中修改 `sys_user` 表的 `password` 字段（MD5 哈希值）。
