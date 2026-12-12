import {
    ArrowRight,
    ArrowUpRight,
    Bell,
    BookOpen,
    Crown,
    Folder,
    MessageSquareText,
    Newspaper,
    ShieldCheck,
    UsersRound,
} from "lucide-react";
import Image from "next/image";
import Link from "next/link";
import { siAndroid, siAntdesign, siApple, siGithub, siGo, siNextdotjs } from "simple-icons";

import { Navigation } from "./navigation";
import { Command } from "./quick-start";
import { Brand, repository } from "./site";
import "./home.css";

const docs = `${repository}#readme`;
const projects = [
    {
        name: "iOS",
        stack: "SwiftUI",
        path: "apps/CraneIOS",
        detail: "iOS 27+ · Xcode",
        icon: siApple,
        color: "#131b2a",
    },
    {
        name: "Android",
        stack: "Jetpack Compose",
        path: "apps/CraneAndroid",
        detail: "API 31+ · Android Studio",
        icon: siAndroid,
        color: "#27ba71",
    },
    {
        name: "HarmonyOS",
        stack: "ArkTS · ArkUI",
        path: "apps/CraneHarmonyOS",
        detail: "API 20+ · DevEco Studio",
        icon: null,
        color: "#135be8",
    },
    {
        name: "Go",
        stack: "Gin",
        path: "services/gin-template",
        detail: "后端 API · PostgreSQL",
        icon: siGo,
        color: "#00a9d6",
    },
    {
        name: "Web",
        stack: "Next.js",
        path: "apps/crane-web",
        detail: "官网 · 账号与合规页面",
        icon: siNextdotjs,
        color: "#151d2e",
    },
    {
        name: "Admin",
        stack: "Ant Design Pro",
        path: "apps/crane-admin",
        detail: "运营后台 · Umi Max",
        icon: siAntdesign,
        color: "#1677ff",
    },
];

const features = [
    {
        icon: UsersRound,
        title: "账号与登录",
        body: "支持密码和验证码登录。官网提供邮箱注册与密码重置，App 可按平台配置第三方登录。",
    },
    {
        icon: Bell,
        title: "消息中心",
        body: "后台可发布消息、查询发布记录。用户在 App 内查看详情，或一键将全部消息标为已读。",
    },
    {
        icon: Crown,
        title: "会员与积分",
        body: "在后台配置会员套餐与权益，查询订单、退款和积分流水。启用支付前需配置对应渠道。",
    },
    {
        icon: Newspaper,
        title: "内容与版本",
        body: "管理文章、分类和媒体资源，配置 App 轮播图，并为不同平台设置版本更新策略。",
    },
    {
        icon: MessageSquareText,
        title: "意见反馈",
        body: "用户可在 App 内提交问题并留下联系方式，运营人员在后台查看反馈、更新处理状态。",
    },
    {
        icon: ShieldCheck,
        title: "权限与审计",
        body: "按岗位为后台账号分配角色和操作权限，通过审计日志追溯关键操作。",
    },
];

const steps = [
    {
        title: "获取模板",
        text: "将仓库克隆到新目录。下文用 MyApp 作为应用名，执行前请换成自己的项目名称和包名。",
        code: `git clone ${repository}.git MyApp\ncd MyApp`,
    },
    {
        title: "预览改名范围",
        text: "在项目根目录运行脚本，检查三端应用、官网、后台和 Go 模块的改名计划。这一步不会写入文件。",
        code: "./scripts/bootstrap.sh MyApp com.example.myapp --dry-run",
    },
    {
        title: "应用更改并构建",
        text: "在终端确认改名。参照 docs/after-bootstrap.md 检查签名和 API 地址，再用对应的开发工具构建应用。",
        code: "./scripts/bootstrap.sh MyApp com.example.myapp",
    },
];

function GitHubIcon() {
    return (
        <svg width="20" height="20" viewBox="0 0 24 24" fill="currentColor" aria-hidden="true">
            <path d={siGithub.path} />
        </svg>
    );
}

export default function Home() {
    return (
        <div id="top">
            <header className="site-header">
                <div className="shell page-nav">
                    <Brand />
                    <Navigation docs={docs} />
                    <div className="nav-actions">
                        <Link href="/login">登录</Link>
                        <a className="btn btn-primary" href="/admin/">
                            管理后台 <ArrowUpRight size={17} />
                        </a>
                    </div>
                </div>
            </header>

            <main>
                <section className="hero" aria-labelledby="hero-title">
                    <Image
                        className="hero-art"
                        src="/flight.webp"
                        width={1942}
                        height={809}
                        alt=""
                        preload
                    />
                    <div className="shell hero-inner">
                        <p className="eyebrow">Native App Starter</p>
                        <h1 id="hero-title">
                            一套工程，
                            <br />
                            <span>三端原生。</span>
                        </h1>
                        <p className="hero-lead">
                            CraneStarter 提供 iOS、Android 和 HarmonyOS 原生工程，
                            <span>共用一套 Go 后端</span>，配有运营后台和官网。
                        </p>
                        <div className="hero-actions">
                            <a className="btn btn-primary" href="#start">
                                快速开始 <ArrowRight size={19} />
                            </a>
                            <a
                                className="btn btn-outline"
                                href={repository}
                                target="_blank"
                                rel="noreferrer"
                            >
                                <GitHubIcon /> GitHub 仓库
                            </a>
                        </div>
                    </div>
                </section>

                <section id="platforms" aria-label="平台与技术栈">
                    <ul className="shell platforms">
                        {projects.map(({ name, stack, icon, color }) => (
                            <li key={name}>
                                <svg
                                    viewBox="0 0 24 24"
                                    fill={color}
                                    aria-hidden="true"
                                    width="36"
                                    height="36"
                                >
                                    {icon ? (
                                        <path d={icon.path} />
                                    ) : (
                                        <>
                                            <circle
                                                cx="12"
                                                cy="10.3"
                                                r="9.2"
                                                fill="none"
                                                stroke={color}
                                                strokeWidth="1.9"
                                            />
                                            <path d="M5.8 22h12.4v1.9H5.8z" />
                                        </>
                                    )}
                                </svg>
                                <div>
                                    <strong>{name}</strong>
                                    <span>{stack}</span>
                                </div>
                            </li>
                        ))}
                    </ul>
                </section>

                <section id="capabilities" className="shell home-section">
                    <div className="section-heading">
                        <p className="eyebrow">Features</p>
                        <h2>内置业务模块</h2>
                    </div>
                    <div className="feature-grid">
                        {features.map(({ icon: Icon, title, body }) => (
                            <article key={title}>
                                <div className="feature-title">
                                    <Icon size={25} strokeWidth={1.8} />
                                    <h3>{title}</h3>
                                </div>
                                <p>{body}</p>
                            </article>
                        ))}
                    </div>
                    <div className="feature-access">
                        <a className="text-link" href="/admin/">
                            进入管理后台 <ArrowUpRight size={17} />
                        </a>
                        <span>需使用管理员账号登录</span>
                    </div>
                </section>

                <section id="architecture">
                    <div className="shell home-section workspace">
                        <div>
                            <p className="eyebrow">Architecture</p>
                            <h2>工程结构</h2>
                            <p className="section-copy">
                                三个客户端各自使用原生框架，共用一套 Go API。官网和管理后台是独立的
                                Web 工程，可以分别开发和构建。
                            </p>
                            <p className="section-copy">
                                以个人资料为例，三端登录后都通过同一个接口获取用户信息。
                            </p>
                            <code className="api-example">GET /api/v1/account/profile</code>
                            <a className="text-link" href={docs} target="_blank" rel="noreferrer">
                                <BookOpen size={18} /> 阅读项目文档 <ArrowUpRight size={16} />
                            </a>
                        </div>
                        <div className="project-list">
                            <h3>
                                <GitHubIcon /> CraneStarter
                            </h3>
                            <dl>
                                {projects.map(({ path, detail }) => (
                                    <div key={path}>
                                        <dt>
                                            <Folder size={17} />
                                            <code>{path}</code>
                                        </dt>
                                        <dd>{detail}</dd>
                                    </div>
                                ))}
                            </dl>
                        </div>
                    </div>
                </section>

                <section id="start" className="shell home-section">
                    <div className="section-heading">
                        <p className="eyebrow">Quick start</p>
                        <h2>从模板创建新应用</h2>
                        <p className="section-copy">
                            准备好 Git、Bash 和 Python 3。如需生成 App 图标，请先安装 Pillow。
                        </p>
                    </div>
                    <ol className="steps">
                        {steps.map(({ title, text, code }) => (
                            <li key={title}>
                                <div>
                                    <h3>{title}</h3>
                                    <p>{text}</p>
                                </div>
                                <Command code={code} />
                            </li>
                        ))}
                    </ol>
                    <p className="setup-note">
                        需要联调后端时，在 <code>services/gin-template</code>{" "}
                        按配置示例连接数据库，运行 <code>go run ./cmd/server</code> 启动服务，再通过{" "}
                        <code>GET /health</code> 检查运行状态。
                    </p>
                </section>
            </main>

            <footer className="site-footer">
                <div className="shell footer-inner">
                    <Brand />
                    <div className="footer-links">
                        <Link href="/register">注册账号</Link>
                        <Link href="/legal">合规文件</Link>
                        <Link href="/legal/privacy-policy">隐私政策</Link>
                        <a href={repository} target="_blank" rel="noreferrer">
                            GitHub <ArrowUpRight size={14} />
                        </a>
                    </div>
                    <span>© 2026 CraneStarter</span>
                </div>
            </footer>
        </div>
    );
}
