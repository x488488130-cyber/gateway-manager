# Gateway Manager

Gateway Manager 是一个基于 Go 语言开发的轻量级 API 网关系统。它提供了高性能的反向代理功能，并配套了一个可视化的管理后台，用于动态管理路由、服务、部署和用户。

## ✨ 功能特性

*   **高性能反向代理**：基于 Go 的 `httputil.ReverseProxy` 实现，支持高效的请求转发。
*   **可视化管理后台**：提供基于 Web 的 Dashboard，方便进行系统配置和监控。
*   **动态路由管理**：支持实时添加、修改和删除路由规则，无需重启服务。
*   **多维度管理**：
    *   **服务管理 (Services)**：管理后端服务。
    *   **API 管理 (APIs)**：定义和管理对外暴露的 API 接口。
    *   **部署管理 (Deployments)**：支持服务的版本部署和回滚。
*   **数据持久化**：
    *   默认支持 PostgreSQL 数据库。
    *   **自动降级**：如果数据库不可用，自动降级为内存存储模式 (In-Memory)，方便本地开发和测试。
*   **用户认证**：内置基础的用户认证和权限管理。

## 🐳 Docker 部署

我们采用**先构建镜像，再编排启动**的流程。

### 第一步：构建 Docker 镜像

在项目根目录下运行以下命令，将代码打包成 Docker 镜像并保存到本地：

```bash
docker build -t gateway-manager:latest .
```

### 第二步：使用 Docker Compose 启动

构建完成后，使用 `docker-compose` 启动服务（包含网关和数据库）：

```bash
docker-compose up -d
```

启动后：
*   **管理后台**: `http://localhost:8081/dashboard/`
*   **网关代理**: `http://localhost:8080`
*   **数据库**: 自动创建并连接 (PostgreSQL)

### 常用管理命令

*   **停止服务**: `docker-compose down`
*   **查看日志**: `docker-compose logs -f`
*   **重新构建**: 如果修改了代码，需要重复“第一步”重新构建镜像，然后重启服务：
    ```bash
    docker build -t gateway-manager:latest .
    docker-compose up -d
    ```

## � 快速开始 (本地开发)

### 1. 环境要求

*   Go 1.25+
*   PostgreSQL (可选，未配置时将使用内存存储)

### 2. 运行项目

直接使用 Go 命令启动服务：

```bash
go run cmd/server/main.go
```

启动成功后，你将看到以下日志：
```text
Using Postgres store (or "DB unavailable, using memory store...")
Starting Admin API on :8081
Starting Gateway Proxy on :8080
```

### 3. 访问管理后台

打开浏览器访问：

*   **地址**: `http://localhost:8081/dashboard/`
*   **默认账号**: `admin`
*   **默认密码**: `admin`

### 4. 测试网关代理

配置好路由后（例如将 `/api/v1` 转发到 `http://localhost:3000`），可以通过网关端口访问：

```bash
curl http://localhost:8080/api/v1/users
```

## ⚙️ 配置说明

可以通过设置环境变量来配置系统：

| 环境变量 | 说明 | 默认值 |
| :--- | :--- | :--- |
| `GATEWAY_DB_DSN` | PostgreSQL 数据库连接字符串 | `postgres://postgres:123456@localhost:5432/gateway?sslmode=disable` |

如果未设置 `GATEWAY_DB_DSN` 或连接失败，系统将自动使用**内存存储**模式。

## 📂 项目结构

```text
.
├── cmd/
│   └── server/      # 程序入口
├── internal/
│   ├── api/         # 管理后台 API 实现
│   ├── model/       # 数据模型定义
│   ├── proxy/       # 反向代理核心逻辑
│   └── store/       # 数据存储层 (Postgres & Memory)
├── web/             # 前端静态资源 (HTML/JS/CSS)
├── go.mod           # Go 依赖管理
└── README.md        # 项目文档
```

## 🛠️ 开发与贡献

1.  **API 接口**：管理后台 API 监听在 `:8081` 端口。
2.  **网关代理**：代理服务监听在 `:8080` 端口。

欢迎提交 Issue 和 Pull Request！
