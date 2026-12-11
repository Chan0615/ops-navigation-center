# CHAN导航中心安装与启动

## 1. 本机环境

当前开发环境已确认：

```text
Go     go1.22.12 windows/amd64
Node   v24.14.1
npm    11.11.0
```

Go 已经安装，可以直接使用。其他电脑安装 Go 时，建议安装 Go 1.22 或更高版本。

Windows 安装步骤：

1. 打开 https://go.dev/dl/ 下载 Windows amd64 安装包。
2. 按默认选项安装。
3. 重新打开 PowerShell。
4. 执行 `go version`，确认能看到 Go 版本。

前端需要 Node.js 20 或更高版本。当前电脑已经安装 Node.js 24。

macOS 可以使用 Homebrew 安装：

```bash
brew install go
go version
go env GOPATH
```

如果使用 Apple Silicon，下载 Go 安装包时选择 arm64。Intel Mac 选择 amd64。

## 2. 创建数据库

MySQL 服务信息：

```text
地址：192.168.234.129
端口：3306
版本：MySQL 8.0.46
用户：root
```

先登录 MySQL：

```bash
mysql -h 192.168.234.129 -P 3306 -uroot -p
```

执行建表脚本：

```bash
mysql -h 192.168.234.129 -P 3306 -uroot -p < backend/migrations/001_init.sql
```

如果出现 `Access denied for user 'root'@'<client-ip>'`，说明 MySQL 服务已连通，但 root 没有授权当前客户端来源地址。可以在 MySQL 服务器上为本机开发创建独立账号：

```sql
CREATE USER 'ops_navigation'@'192.168.234.1' IDENTIFIED BY 'change-me';
GRANT ALL PRIVILEGES ON ops_navigation.* TO 'ops_navigation'@'192.168.234.1';
FLUSH PRIVILEGES;
```

然后将 `backend/config.yaml` 中的 database.user 和 database.password 改成该账号。生产环境不要使用 root 运行应用。

## 3. 配置和启动后端

复制示例配置并填写数据库密码：

```powershell
Copy-Item backend/config.yaml.example backend/config.yaml
cd backend
go mod tidy
go run ./cmd/server
```

健康检查地址：`http://127.0.0.1:8081/health`。

如果配置文件不在当前目录，可以指定路径：

```powershell
$env:OPS_NAV_CONFIG = "D:\OpsCode\Go_code\ops-navigation-center\backend\config.yaml"
go run ./cmd/server
```

## 4. 启动前端

另开 PowerShell：

```powershell
cd frontend
npm install
npm run dev
```

访问 `http://127.0.0.1:5173`。Vite 会把 `/api` 请求代理到 Go 服务的 8081 端口。

## 5. 登录方式

访问 `http://127.0.0.1:5173/login`，输入 LDAP 用户名和密码登录。平台不提供注册页面，用户账号由 LDAP 服务维护。

后端会把登录请求转发到统一 LDAP 登录接口：

```text
POST http://ldap.api.com:9099/login-new
请求体：{"username": "...", "password": "...", "ouname": "dobest"}
```

开发环境可以临时配置 `auth.dev_user`，跳过登录校验。
