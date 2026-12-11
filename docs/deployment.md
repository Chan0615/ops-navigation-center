# CHAN导航中心 · 部署文档

> 目标环境：内网服务器（Linux amd64）。本地开发环境：Windows，`localhost:5173`（前端）+ `127.0.0.1:8081`（后端）。

## 1. 架构与端口

| 组件 | 说明 | 端口 |
|---|---|---|
| 后端 | Go API（`backend/cmd/server`） | `8081` |
| 前端 | Vue 3 + Ant Design Vue，构建产物为纯静态 | 开发 `5173` / 生产由 Nginx 或后端托管 |
| 上传附件 | 图标/封面等上传后存本地目录，经 `/uploads/` 静态访问 | 同后端端口 |
| 数据库 | MySQL（`ops_navigation` 库） | `3306` |

- 前端请求走相对路径 `/api`、`/health`、`/uploads`，不写死域名，部署到任意地址无需改前端。
- 登录走统一 LDAP 接口（`config.yaml` 的 `ldap` 字段）。

## 2. 多环境配置

后端通过环境变量 `OPS_NAV_CONFIG` 指定配置文件：

| 文件 | 用途 |
|---|---|
| `backend/config.yaml.example` | 配置模板（提交到 git） |
| `backend/config.yaml` | 实际配置（含密钥，**不提交**，已在 .gitignore） |

部署时复制模板并修改：

```bash
cp backend/config.yaml.example backend/config.yaml
```

需要改的三处：

```yaml
server:
  host: 0.0.0.0        # 部署：对所有网卡监听；本地保持 127.0.0.1
  port: 8081

database:
  host: 192.168.234.129
  password: change-me  # 填真实密码；生产建议用最小权限账号而非 root

ldap: http://ldap.api.com:9099/
```

> 开发环境可用 `auth.dev_user` 跳过登录校验；**生产环境请删除该字段**。

## 3. 初始化数据库

在服务器上（或能连通 MySQL 的机器）依次执行迁移脚本：

```bash
mysql -h 192.168.234.129 -P 3306 -uroot -p ops_navigation \
  < backend/migrations/001_init.sql

# 依次执行其余迁移
for f in backend/migrations/00{1,2,3,4}_*.sql; do
  mysql -h 192.168.234.129 -P 3306 -uroot -p ops_navigation < "$f"
done
```

首次启动时若库里没有管理员，后端会自动把最早注册的用户提升为管理员。

## 4. 构建

### 4.1 前端

```bash
cd frontend
npm install
npm run build          # 产出 frontend/dist
```

### 4.2 后端（Linux amd64，离线可用 vendor）

```bash
cd backend
GOOS=linux GOARCH=amd64 go build -mod=vendor -o server ./cmd/server
```

> Windows 服务器省略交叉编译参数：`go build -mod=vendor -o server.exe ./cmd/server`。

## 5. 上传与目录结构

```
/opt/ops-nav/
├── server               # 后端可执行文件
├── config.yaml          # 生产配置
├── uploads/             # 上传附件目录（后端自动创建）
└── static/              # frontend/dist 里的全部内容
```

## 6. 启动

### 6.1 前台启动（验证用）

```bash
cd /opt/ops-nav
OPS_NAV_CONFIG=/opt/ops-nav/config.yaml \
OPS_NAV_UPLOAD_DIR=/opt/ops-nav/uploads \
./server
```

验证：`curl http://127.0.0.1:8081/health` 返回 ok。

### 6.2 systemd 常驻（推荐）

创建 `/etc/systemd/system/ops-nav.service`：

```ini
[Unit]
Description=Ops Navigation Center
After=network-online.target
Wants=network-online.target

[Service]
Type=simple
WorkingDirectory=/opt/ops-nav
Environment=OPS_NAV_CONFIG=/opt/ops-nav/config.yaml
Environment=OPS_NAV_UPLOAD_DIR=/opt/ops-nav/uploads
ExecStart=/opt/ops-nav/server
Restart=always
RestartSec=3

[Install]
WantedBy=multi-user.target
```

```bash
sudo systemctl daemon-reload
sudo systemctl enable --now ops-nav
sudo systemctl status ops-nav
journalctl -u ops-nav -f
```

## 7. Nginx 反向代理（前端 + 接口同域）

后端不托管前端，前端静态用 Nginx 托管，接口反代到 8081：

```nginx
server {
    listen 80;
    server_name <你的IP或域名>;

    root /opt/ops-nav/static;
    index index.html;
    location / {
        try_files $uri $uri/ /index.html;   # SPA fallback
    }

    location /api/ { proxy_pass http://127.0.0.1:8081; }
    location /health { proxy_pass http://127.0.0.1:8081; }

    location /uploads/ {
        proxy_pass http://127.0.0.1:8081;
        client_max_body_size 20m;           # 上传图片/封面
    }
}
```

## 8. 端口与防火墙

- 仅用 Nginx（80 端口）时无需放行 8081，只需放行 80。
- 不挂 Nginx、直接访问 8081 时放行该端口：

```bash
sudo firewall-cmd --permanent --add-port=8081/tcp && sudo firewall-cmd --reload
```

确认服务器能访问内网 MySQL `192.168.234.129:3306` 与 LDAP `ldap.api.com:9099`。

## 9. 常见问题

| 现象 | 排查 |
|---|---|
| 页面打不开 | Nginx 是否启动；后端 `systemctl status ops-nav`；`curl http://127.0.0.1:8081/health` |
| 登录失败 | 确认 `ldap` 地址可达；临时用 `auth.dev_user` 验证是否数据库/网络问题 |
| 图片上传后 404 | 检查 `OPS_NAV_UPLOAD_DIR` 指向持久目录，且 Nginx `/uploads` 反代正常 |
| 数据库连不上 | 服务器到 MySQL 网络、账号授权来源 IP（`root@'<客户端IP>'`） |
| 启动缺少迁移 | 按第 3 节把 `backend/migrations/` 全部执行一遍 |

## 10. 本地开发（开发机）

```bash
# 终端 1：后端（读 backend/config.yaml，127.0.0.1:8081）
cd backend && go run -mod=vendor ./cmd/server

# 终端 2：前端（localhost:5173，/api、/health、/uploads 代理到 8081）
cd frontend && npm run dev
```