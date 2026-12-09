# CraneStarter 官网

CraneStarter 的官网前端，Next.js 16 App Router + Tailwind CSS 4。

## 开发

```bash
npm install
npm run dev
```

打开 <http://localhost:3000>。

## 构建

```bash
npm run build
```

生产使用 `output: "standalone"`，部署脚本会把 `.next/standalone`、`.next/static` 和 `public` 一起打进 `crane-web` 容器。

线上地址：<https://crane.aurvis.com.cn>
后台入口：<https://crane.aurvis.com.cn/admin/>

## 页面结构

- `app/page.tsx`：首页（Hero、能力、架构、平台、快速开始、Admin 预览、CTA）
- `app/legal/`：合规文件静态页。`/legal` 是索引，明细页走 `/legal/<slug>`，清单在 `app/legal/documents.ts`
- `app/globals.css`：品牌色、排版、响应式与所有区块样式
- `public/crane-logo.jpg`：仙鹤品牌标志
- `public/admin-dashboard.png`：Admin 仪表盘截图

部署由本机私有脚本完成，不随仓库分发。
