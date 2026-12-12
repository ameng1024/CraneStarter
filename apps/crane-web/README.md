# CraneStarter 官网

官网使用 Next.js 16 App Router 和 Tailwind CSS 4，包含工程介绍、个人账号和合规文件。

## 本地开发

```bash
npm ci
npm run dev
```

在 [localhost:3000](http://localhost:3000) 查看官网。默认将 API 请求转发到本机 18080 端口。若 Go 服务使用示例配置中的 8080 端口，可改用以下命令。

```bash
API_PROXY_TARGET=http://127.0.0.1:8080 npm run dev
```

账号功能依赖 Go 服务。管理后台是独立工程，本地按仓库根目录的说明单独启动。线上由反向代理将 [管理后台](https://crane.aurvis.com.cn/admin/) 和 API 挂在 [官网](https://crane.aurvis.com.cn) 同一域名下。

## 页面与资源

- `app/page.tsx` 包含首页、技术栈、业务模块、工程结构和快速开始。
- `app/home.css` 管理首页布局，`app/globals.css` 定义全站颜色、排版和内页样式。
- `app/(auth)/` 包含登录、邮箱注册和找回密码。个人资料和注销页位于 `app/account/`。
- `app/legal/documents.ts` 列出合规文件，`app/legal/content/` 保存正文。官网和 App 沿用 `/legal/<slug>` 地址。
- `public/crane-logo.jpg` 和 `public/crane-icon.png` 为品牌标识，`public/flight.webp` 为首页和登录区插画。

## 检查与构建

```bash
npm run lint
npx tsc --noEmit
npm run build
```

生产构建使用 `output: "standalone"`，部署时一起打包 `.next/standalone`、`.next/static` 和 `public`。部署脚本不随仓库分发。
