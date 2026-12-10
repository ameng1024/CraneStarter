# 🚀 使用此模板创建新项目

## 方式一：GitHub 网页操作（推荐）

### 1. 点击 "Use this template" 按钮

在 GitHub 仓库页面右上角，点击绿色的 **"Use this template"** 按钮，然后选择 **"Create a new repository"**。

### 2. 填写新项目信息

- **Repository name**: 你的新项目名称
- **Description**: 项目描述（可选）
- **Public/Private**: 选择公开或私有
- 点击 **"Create repository"**

### 3. 克隆新项目到本地

```bash
git clone https://github.com/your-username/your-new-project.git
cd your-new-project/services/gin-template
```

### 4. 运行初始化脚本

```bash
# 自动替换项目信息
bash scripts/init-project.sh

# 或者手动替换
go mod edit -module github.com/your-username/your-new-project
# 然后批量替换代码中的导入路径
```

### 5. 安装依赖

```bash
go mod tidy
make install-tools
```

### 6. 生成 Swagger 文档

```bash
make swagger
```

### 7. 配置数据库

编辑 `config/config.yaml`，配置数据库连接信息。

### 8. 运行项目

```bash
make run
# 访问 http://localhost:8080/swagger/index.html
```

完成！🎉

---

## 方式二：命令行操作

### 创建独立的后端项目

```bash
# 从 CraneStarter 提取后端模板，并按提示输入新 Go 模块路径
git clone https://github.com/ameng1024/CraneStarter.git
bash CraneStarter/services/gin-template/scripts/create-project.sh your-new-project
cd your-new-project

# 安装依赖并运行
go mod tidy
make install-tools
make swagger
make run
```

---

## 初始化脚本说明

`scripts/init-project.sh` 脚本会自动完成以下操作：

1. 替换 `go.mod` 中的模块路径，并更新 Go 导入和开发工具配置
2. 更新 README 中的项目名以及 Swagger 标题和联系人
3. 准备 `.env`、下载 Go 依赖，并按提示选择是否初始化数据库

### 脚本用法

```bash
bash scripts/init-project.sh
```

按提示输入 Go 模块路径（如 `github.com/mycompany/my-api`）和项目显示名称。

---

## 配置检查清单

完成初始化后，检查以下配置：

- [ ] 数据库连接信息（`config/config.yaml`）
- [ ] JWT 密钥（建议使用环境变量）
- [ ] Redis 配置（如果使用）
- [ ] Sentry DSN（如果启用错误追踪）
- [ ] Jaeger endpoint（如果启用分布式追踪）

---

## 可选功能配置

### Swagger 文档

- 访问地址：`http://localhost:8080/swagger/index.html`
- 更新文档：`make swagger`

### Pprof 性能分析

```yaml
# config/config.yaml
pprof:
  enabled: true
```

访问：`http://localhost:8080/debug/pprof/`

### Sentry 错误追踪

```yaml
# config/config.yaml
sentry:
  enabled: true
  dsn: "your-sentry-dsn"
  environment: production
```

### OpenTelemetry 追踪

```bash
# 启动 Jaeger
docker run -d -p 16686:16686 -p 14268:14268 jaegertracing/all-in-one:latest
```

```yaml
# config/config.yaml
tracing:
  enabled: true
  service_name: your-service-name
  jaeger_endpoint: http://localhost:14268/api/traces
```

---

## 需要帮助？

- 📖 [完整文档](../README.md)
- 🚀 [快速开始](../docs/QUICKSTART_FEATURES.md)
- 📚 [功能指南](../docs/FEATURES.md)
- 📝 [更新日志](../CHANGELOG.md)

---

## 下一步

1. 阅读 [docs/FEATURES.md](../docs/FEATURES.md) 了解所有功能
2. 根据需求启用/禁用可选功能
3. 添加你的业务逻辑
4. 编写测试用例
5. 配置 CI/CD

祝开发顺利！🚀
