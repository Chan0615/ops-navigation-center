# CHAN导航中心

CHAN导航中心用于集中维护公司内部系统入口，替代分散的浏览器收藏夹。

## 目标

让用户可以按系统、团队、环境和标签快速找到内部平台，并维护每个系统的负责人、访问地址和展示信息。

## MVP 范围

- LDAP 登录
- 系统目录和个人收藏
- 系统名称、URL、图标、封面图、描述和负责人维护
- 分类和标签
- 搜索、置顶、最近访问
- 系统启用状态和维护状态
- 负责人和管理员权限

## 技术结构

```text
backend/       Go API
frontend/      Vue 3 + Ant Design Vue
migrations/    MySQL migration
docs/          设计文档
deploy/        部署文件
```

详细规划见 [docs/product-plan.md](docs/product-plan.md)。

安装和启动见 [docs/getting-started.md](docs/getting-started.md)。

## Go 环境安装

项目使用 Go 1.22 或更高版本。

### Windows

1. 访问 https://go.dev/dl/ 下载 Windows amd64 安装包。
2. 使用默认选项完成安装。
3. 关闭并重新打开 PowerShell。
4. 验证安装：

```powershell
go version
go env GOPATH
```

如果输出中能看到 Go 版本和 GOPATH，环境已经可以使用。

### macOS

使用 Homebrew 安装：

```bash
brew install go
go version
go env GOPATH
```

也可以从 https://go.dev/dl/ 下载 macOS 安装包。Apple Silicon 设备选择 arm64，Intel 设备选择 amd64。

### 启动后端

```bash
cd backend
go mod tidy
go run ./cmd/server
```
