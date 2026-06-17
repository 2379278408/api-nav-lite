# API Nav Lite

基于开源项目整理的自用版 API 服务导航系统。

我对原项目做了面向实际使用场景的裁剪与整理，移除了不需要的展示内容和冗余模块，保留了 API 导航、资源分类、投稿入口和后台管理等核心功能，方便个人或小团队进行私有部署和日常维护。

## 项目定位

- 自用型 API 服务导航站
- 基于开源项目二次整理
- 面向轻量部署和内容维护
- 适合内部资源归档与统一入口管理

---

## 文档

- [部署指南](docs/DEPLOYMENT.md) — 二进制、源码、Docker、Nginx、systemd 完整部署说明
- [API 接口概览](docs/API_OVERVIEW.md) — 公开接口与管理员接口速查
- [二次开发与自定义指南](docs/CUSTOMIZATION.md) — 主题修改、新增配置字段、新增广告位、扩展后台页面

---

## 核心特性

### 前端展示
- **现代化界面**：半透明导航栏、精致卡片、圆角设计、明暗主题切换
- **网站详情页**：支持多 Tab（概览 / 定价 / 评论），展示运行状态、支持模型、支付方式、截图等
- **智能搜索**：首页实时过滤，支持按分类、评分、评论数、 newest 排序
- **SEO 全面优化**：Open Graph、Twitter Card、JSON-LD 结构化数据、Canonical URL、Robots 自定义
- **友情链接**：后台可配置，首页页脚自动展示
- **广告系统**：多广告位（首页顶部/底部、详情页、关于页、投稿页），支持 HTML/图片/文本三种类型，后台管理投放时段与开关

### 用户互动
- **匿名评分**：访客无需登录即可为服务商打分，自动计算并缓存平均分
- **匿名评论**：支持昵称 + 内容投稿，提交后进入审核状态，通过后前台展示
- **网站投稿**：访客可提交新的 API 服务商，管理员后台审核通过后自动创建网站记录

### 管理员后台
- **仪表盘**：SSE 实时数据推送，展示站点统计概览
- **网站管理**：
  - 分类管理：支持一级/二级分类，图标中文化
  - 网站列表：单条新增（自动抓取标题、Logo、描述）+ 批量新增 + 编辑 + 删除
  - 高级字段：富文本介绍、截图、支持模型、定价信息、健康状态、标签、支付方式
  - 精选 / 推荐标记
- **字典管理**：模型字典、标签字典、支付方式字典，支持排序与启用开关
- **评论审核**：后台列表查看、状态变更（通过/拒绝）、管理员备注
- **评分管理**：查看所有评分记录，支持修改分数、删除后自动重算站点平均分
- **用户管理**：查看管理员账号列表、状态管理
- **投稿审核**：查看用户提交的站点信息，一键审核通过并自动入库
- **系统设置**：
  - 网站基础信息（标题、关键词、描述、版权、Logo、Favicon、备案）
  - 关于页面（Markdown 编辑器，支持启用/禁用）
  - 网站语言、默认排序、匿名评分/评论/投稿开关
  - 健康检查配置（间隔、失败阈值、手动触发）
  - 首页布局（每行卡片数、精选/推荐区块显示开关）
  - SEO 设置（作者、OG 图片、Twitter Card、Canonical、Robots）
  - 友情链接（JSON 配置）
  - 广告管理（完整 CRUD，按广告位筛选）

### 技术特性
- **单二进制部署**：编译后仅需一个可执行文件 + SQLite 数据库文件
- **模板嵌入**：使用 `embed.FS` 将前端模板与静态资源打包进二进制
- **JWT 认证**：管理后台采用 Token 认证，支持 Header 与 Cookie 双通道
- **健康检查**：内置定时探测，检测站点在线状态、可用率、平均延迟
- **gorm-gen**：类型安全的查询构造，自动生成 DAO 层代码

---

## 运行环境

- Go 1.22+
- SQLite（内置，无需额外安装）

---

## 快速开始

### 1. 二进制运行

准备好当前仓库编译出的二进制文件后运行：

```bash
export API_NAV_SECURITY_JWT_KEY="replace-with-a-strong-random-secret"

./api-nav -conf config/prod.yml
```

> **macOS 提示**：若提示“无法检查是否包含恶意软件”，请前往“系统设置 > 隐私与安全性 > 安全性”点击“仍然允许”。

### 2. 源码编译运行

```bash
# 1. 安装依赖
go mod tidy

# 2. 编译
go build -o ./bin/api-nav ./cmd/server

# 3. 首次启动（自动生成 SQLite 数据库与表结构）
export API_NAV_SECURITY_JWT_KEY="replace-with-a-strong-random-secret"

./bin/api-nav -conf=config/prod.yml
```

默认监听 `0.0.0.0:8000`，浏览器访问 http://127.0.0.1:8000。

生产环境支持使用环境变量覆盖配置项，命名规则为 `API_NAV_<DOT_KEY>`，例如：

```bash
export API_NAV_SECURITY_JWT_KEY="replace-with-a-strong-random-secret"
export API_NAV_HTTP_PORT="8080"
```

`config/prod.yml` 中的 `security.jwt.key` 需要通过环境变量注入，应用在生产环境下会拒绝使用内置默认值启动。

如需在 HTTPS 反向代理后强制后台登录与改密只走加密链路，可在 `config/prod.yml` 中开启：

```yaml
security:
  auth:
    require_https: true
    trusted_proxies:
      - 127.0.0.1/32
      - 10.0.0.0/8
      - 172.16.0.0/12
      - 192.168.0.0/16
      - <你的负载均衡或反向代理出口 IP/CIDR>
```

### 3. Docker 运行

```bash
docker run -i -t --restart always -p 8000:8000 \
  --name api-nav \
  -v ./data/storage:/data/app/storage \
  your-image:latest
```

或使用 Docker Compose：

```yaml
services:
  api-nav:
    stdin_open: true
    tty: true
    restart: always
    ports:
      - 8000:8000
    container_name: api-nav
    image: your-image:latest
    volumes:
      - ./data/storage:/data/app/storage
```

---

## 默认账号

首次启动后，系统会自动创建默认管理员账号：

| 字段   | 值       |
| ------ | -------- |
| 用户名 | `admin`  |
| 密码   | `admin`  |

> **重要**：生产环境请务必修改默认密码！登录后台后前往“个人中心”修改。

---

## 项目结构

```
project-root/
├── api/v1/               # API 协议定义（Request/Response 结构体）
├── cmd/server/           # 主程序入口
├── config/               # 配置文件（dev/prod/test）
├── internal/
│   ├── dal/model/        # GORM 数据模型
│   ├── dal/query/        # gorm-gen 自动生成的查询代码
│   ├── dal/repository/   # 数据仓库与初始化逻辑
│   ├── handler/          # HTTP 请求处理器
│   │   ├── admin/        # 管理员后台 API
│   │   ├── adminext/     # 扩展后台 API（评论/评分/字典/广告等）
│   │   ├── publicapi/    # 公开 API（站点列表/详情/评分/评论/广告等）
│   │   └── user/         # 用户认证相关
│   ├── healthcheck/      # 站点健康检查定时任务
│   ├── i18n/             # 国际化文案
│   ├── middleware/       # Gin 中间件（JWT/权限/跨域等）
│   ├── server/           # HTTP 服务器与路由注册
│   └── service/          # 业务逻辑层
├── pkg/                  # 公共工具包（JWT/日志/加密等）
├── storage/              # SQLite 数据库文件存放目录
├── web/
│   ├── static/           # 静态资源（CSS/JS/图片）
│   └── templates/        # HTML 模板（Go template）
│       ├── index/        # 前台页面（首页/详情/关于/投稿）
│       ├── admin/        # 后台管理页面
│       ├── adminext/     # 扩展后台页面（设置/评论/评分等）
│       └── config/       # 基础配置页面
└── README.md
```

---

## 主要配置文件

`config/prod.yml` 示例：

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

---

## 二次开发指南

### 修改模板

本项目使用 Go 1.16+ 的 `embed.FS` 将模板打包进二进制，**修改模板后需要重新编译**才能生效：

```bash
go build -o ./bin/api-nav ./cmd/server
```

### 修改数据模型

若新增或修改了 `internal/dal/model/` 下的模型文件，需要更新 gorm-gen 生成的查询代码：

```bash
go run ./cmd/gen
```

或手动同步 `internal/dal/query/*.gen.go` 中的字段映射。

### 添加新的广告位

1. 在 `web/templates/index/*.html` 中插入广告容器：
   ```html
   <div id="ad-your-slot" style="max-width:1200px;margin:0 auto;padding:24px;"></div>
   ```
2. 在同页面的 `<script>` 中调用：
   ```javascript
   loadAds('your_slot', 'ad-your-slot');
   ```
3. 后台“广告管理”中新建广告，选择广告位 `your_slot` 即可。

---

## 技术栈

| 层级       | 技术选型                                          |
| ---------- | ------------------------------------------------- |
| 后端框架   | Go 1.22 + Gin                                     |
| ORM        | GORM + gorm-gen                                   |
| 数据库     | SQLite（轻量级，零配置）                          |
| 前端样式   | 纯手写 CSS 与响应式模板                           |
| 模板引擎   | Go html/template + embed.FS                       |
| 后台 UI    | Light-Year Admin（Bootstrap 4 中文后台模板）      |
| 认证       | JWT（github.com/golang-jwt/jwt/v5）               |
| 部署       | 单二进制 / Docker                                 |

---

## 维护说明

请根据你的品牌信息补充维护方、官网、联系方式和对外说明。

---

## 许可证

请根据你的发布策略补充许可证文本与版权声明。
