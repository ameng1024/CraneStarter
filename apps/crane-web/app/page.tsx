import Image from "next/image";
import type { ReactNode } from "react";

type IconName =
  | "devices"
  | "layers"
  | "shield"
  | "palette"
  | "terminal"
  | "server"
  | "check"
  | "arrow"
  | "spark"
  | "code"
  | "menu";

function Icon({ name, size = 20 }: { name: IconName; size?: number }) {
  const common = {
    width: size,
    height: size,
    viewBox: "0 0 24 24",
    fill: "none",
    stroke: "currentColor",
    strokeWidth: 1.7,
    strokeLinecap: "round" as const,
    strokeLinejoin: "round" as const,
    "aria-hidden": true,
  };

  const paths: Record<IconName, ReactNode> = {
    devices: (
      <>
        <rect x="2.5" y="4" width="13" height="16" rx="2.5" />
        <path d="M6 17.5h6" />
        <rect x="16.5" y="8" width="5" height="12" rx="1.6" />
      </>
    ),
    layers: (
      <>
        <path d="m12 3 8.5 4.5L12 12 3.5 7.5 12 3Z" />
        <path d="m3.5 12 8.5 4.5 8.5-4.5" />
        <path d="m3.5 16.5 8.5 4.5 8.5-4.5" />
      </>
    ),
    shield: (
      <>
        <path d="M12 3.2 19 6v5.4c0 4.2-2.9 7.6-7 9.4-4.1-1.8-7-5.2-7-9.4V6l7-2.8Z" />
        <path d="m9 12 2 2 4-4.2" />
      </>
    ),
    palette: (
      <>
        <path d="M12 3a9 9 0 1 0 0 18h1.1a1.9 1.9 0 0 0 .6-3.7 1.8 1.8 0 0 1 1.1-3.4h2.1A4.1 4.1 0 0 0 21 9.8 7.1 7.1 0 0 0 12 3Z" />
        <circle cx="7.5" cy="10" r="1" fill="currentColor" stroke="none" />
        <circle cx="10" cy="6.8" r="1" fill="currentColor" stroke="none" />
        <circle cx="14" cy="6.8" r="1" fill="currentColor" stroke="none" />
        <circle cx="16.5" cy="10" r="1" fill="currentColor" stroke="none" />
      </>
    ),
    terminal: (
      <>
        <rect x="3" y="4" width="18" height="16" rx="2.5" />
        <path d="m7 9 2.5 2.5L7 14" />
        <path d="M12.5 14H17" />
      </>
    ),
    server: (
      <>
        <rect x="3" y="3.5" width="18" height="7" rx="2" />
        <rect x="3" y="13.5" width="18" height="7" rx="2" />
        <path d="M7 7h.01M7 17h.01" />
        <path d="M11 7h6M11 17h6" />
      </>
    ),
    check: <path d="m5 12.5 4.2 4.2L19 7" />,
    arrow: (
      <>
        <path d="M5 12h14" />
        <path d="m13 6 6 6-6 6" />
      </>
    ),
    spark: (
      <>
        <path d="m12 3 1.8 5.2L19 10l-5.2 1.8L12 17l-1.8-5.2L5 10l5.2-1.8L12 3Z" />
        <path d="m19 16 .8 2.2L22 19l-2.2.8L19 22l-.8-2.2L16 19l2.2-.8L19 16Z" />
      </>
    ),
    code: (
      <>
        <path d="m8 7-5 5 5 5" />
        <path d="m16 7 5 5-5 5" />
        <path d="m13.5 5-3 14" />
      </>
    ),
    menu: <path d="M4 7h16M4 12h16M4 17h16" />,
  };

  return <svg {...common}>{paths[name]}</svg>;
}

function SectionHead({
  eyebrow,
  title,
  intro,
}: {
  eyebrow: string;
  title: ReactNode;
  intro?: string;
}) {
  return (
    <div className="section-head">
      <p className="eyebrow">{eyebrow}</p>
      <h2>{title}</h2>
      {intro ? <p className="section-intro">{intro}</p> : null}
    </div>
  );
}

const features = [
  {
    icon: "devices" as IconName,
    no: "01",
    title: "三端原生，同构起步",
    body: "iOS、Android、HarmonyOS 共用同一套分层、命名和资源约定。不是 WebView，也不是跨端壳，三端都保留原生能力。",
  },
  {
    icon: "layers" as IconName,
    no: "02",
    title: "一套接口契约",
    body: "三端网络层统一按 code / message / data 处理，后端换语言、换部署，只改 base URL 和错误映射，不动页面。",
  },
  {
    icon: "palette" as IconName,
    no: "03",
    title: "设计系统先行",
    body: "颜色、字体、间距和通用组件先落在 DesignSystem 里，业务页面只组合，不重复造按钮和卡片。",
  },
  {
    icon: "shield" as IconName,
    no: "04",
    title: "会话与偏好内置",
    body: "Keychain、DataStore、Preferences 三端各自实现 Token 存储，外观跟随系统，中英文资源开箱可用。",
  },
  {
    icon: "terminal" as IconName,
    no: "05",
    title: "一次改名，直接开工",
    body: "跑一次 bootstrap.sh，应用名、Bundle ID、包名、target 和模块引用一起改完，不留下模板痕迹。",
  },
  {
    icon: "server" as IconName,
    no: "06",
    title: "后端与后台同仓",
    body: "Go + Gin 服务模板、Admin 管理端和 Docker 部署脚本都在仓库里，从 App 到运营后台不用另起炉灶。",
  },
];

const platforms = [
  {
    name: "iOS",
    tag: "SwiftUI",
    version: "iOS 27+",
    body: "SwiftUI + async/await，Keychain 会话，String Catalog 多语言。",
    accent: "ios",
  },
  {
    name: "Android",
    tag: "Compose",
    version: "minSdk 31",
    body: "Jetpack Compose + Material 3，OkHttp 网络层，DataStore 持久化。",
    accent: "android",
  },
  {
    name: "HarmonyOS",
    tag: "ArkTS",
    version: "ArkUI V2",
    body: "ArkTS + ArkUI V2，Preferences 会话，一套 Tabs 与导航骨架。",
    accent: "harmony",
  },
];

const stackRows = [
  {
    label: "apps",
    value: "CraneIOS / CraneAndroid / CraneHarmonyOS",
    note: "三端原生 App",
  },
  {
    label: "contract",
    value: "{ code, message, data }",
    note: "统一响应契约",
  },
  {
    label: "services",
    value: "gin-template",
    note: "Go + Gin 服务模板",
  },
  {
    label: "deploy",
    value: "Docker + Nginx + PostgreSQL",
    note: "生产部署骨架",
  },
];

export default function Home() {
  return (
    <div id="top" className="site">
      <header className="site-header">
        <div className="shell nav">
          <a className="brand" href="#top" aria-label="CraneStarter 首页">
            <span className="brand-mark">
              <Image src="/crane-logo.jpg" alt="" width={44} height={44} priority />
            </span>
            <span className="brand-name">CraneStarter</span>
          </a>

          <nav className="nav-links" aria-label="主导航">
            <a href="#capabilities">能力</a>
            <a href="#architecture">架构</a>
            <a href="#platforms">平台</a>
            <a href="#start">快速开始</a>
            <a
              href="https://github.com/ameng1024/CraneStarter"
              target="_blank"
              rel="noreferrer"
            >
              GitHub
            </a>
          </nav>

          <div className="nav-actions">
            <a
              className="btn btn-quiet nav-docs"
              href="https://github.com/ameng1024/CraneStarter#readme"
              target="_blank"
              rel="noreferrer"
            >
              文档
            </a>
            <a className="btn btn-outline" href="/login">
              登录
            </a>
            <a className="btn btn-dark" href="/admin/">
              进入 Admin
              <Icon name="arrow" size={16} />
            </a>
          </div>

          <details className="mobile-nav">
            <summary aria-label="打开菜单">
              <Icon name="menu" size={22} />
            </summary>
            <div className="mobile-nav-panel">
              <a href="#capabilities">能力</a>
              <a href="#architecture">架构</a>
              <a href="#platforms">平台</a>
              <a href="#start">快速开始</a>
              <a href="https://github.com/ameng1024/CraneStarter" target="_blank" rel="noreferrer">
                GitHub
              </a>
              <a href="/login">登录</a>
              <a href="/register">注册</a>
              <a href="/admin/">进入 Admin</a>
            </div>
          </details>
        </div>
      </header>

      <main>
        <section className="hero">
          <div className="hero-wash" aria-hidden="true" />
          <div className="hero-ring" aria-hidden="true" />
          <div className="shell hero-grid">
            <div className="hero-copy">
              <p className="eyebrow hero-eyebrow">
                <span className="live-dot" />
                NATIVE MULTI-PLATFORM STARTER
              </p>
              <h1>
                让多端开发，
                <br />
                <span className="ink-red">回到一套工程。</span>
              </h1>
              <p className="hero-lead">
                CraneStarter 把 iOS、Android、HarmonyOS 三端原生工程，收敛成同一套目录约定、设计语言和接口契约。
                克隆、改名，然后直接写业务。
              </p>

              <div className="hero-actions">
                <a className="btn btn-red btn-lg" href="#start">
                  五分钟跑起来
                  <Icon name="arrow" size={17} />
                </a>
                <a className="btn btn-outline btn-lg" href="#architecture">
                  看工程结构
                </a>
              </div>

              <div className="hero-facts">
                <span>
                  <strong>3</strong> 个原生端
                </span>
                <span>
                  <strong>1</strong> 套接口契约
                </span>
                <span>
                  <strong>0</strong> 个业务样板
                </span>
              </div>
            </div>

            <div className="hero-art" aria-label="CraneStarter 品牌与平台示意">
              <div className="hero-art-label">CRANESTARTER / 2026</div>
              <div className="hero-logo-stage">
                <div className="hero-logo-halo" />
                <Image
                  className="hero-logo"
                  src="/crane-logo.jpg"
                  alt="CraneStarter 仙鹤品牌标志"
                  width={520}
                  height={520}
                  priority
                />
              </div>

              <div className="float-card float-ios">
                <span className="float-dot" />
                iOS 27+
                <small>SwiftUI</small>
              </div>
              <div className="float-card float-android">
                <span className="float-dot" />
                Android
                <small>Compose</small>
              </div>
              <div className="float-card float-harmony">
                <span className="float-dot" />
                HarmonyOS
                <small>ArkTS</small>
              </div>

              <div className="code-ticket" aria-hidden="true">
                <div className="code-ticket-dots">
                  <i />
                  <i />
                  <i />
                </div>
                <pre>
                  <code>{`GET /api/v1/profile

{
  "code": 0,
  "message": "success",
  "data": { ... }
}`}</code>
                </pre>
              </div>
            </div>
          </div>
        </section>

        <section className="stat-band" aria-label="CraneStarter 概览">
          <div className="shell stat-grid">
            <div>
              <span className="stat-num">3</span>
              <span className="stat-label">端原生工程</span>
              <small>iOS · Android · HarmonyOS</small>
            </div>
            <div>
              <span className="stat-num">1</span>
              <span className="stat-label">套响应契约</span>
              <small>code / message / data</small>
            </div>
            <div>
              <span className="stat-num">7</span>
              <span className="stat-label">项内置能力</span>
              <small>网络 · 会话 · 外观 · 多语言</small>
            </div>
            <div>
              <span className="stat-num">1</span>
              <span className="stat-label">次改名脚本</span>
              <small>从模板到自己的 App</small>
            </div>
          </div>
        </section>

        <section className="section" id="capabilities">
          <div className="shell">
            <SectionHead
              eyebrow="WHAT'S INSIDE"
              title={
                <>
                  不是脚手架，
                  <br />
                  是一套能长期演进的工程约定。
                </>
              }
              intro="模板只负责把重复的部分做对。业务怎么长，仍然由你决定。"
            />

            <div className="feature-grid">
              {features.map((feature) => (
                <article className="feature-card" key={feature.no}>
                  <div className="feature-top">
                    <span className="feature-icon">
                      <Icon name={feature.icon} size={22} />
                    </span>
                    <span className="feature-no">{feature.no}</span>
                  </div>
                  <h3>{feature.title}</h3>
                  <p>{feature.body}</p>
                </article>
              ))}
            </div>
          </div>
        </section>

        <section className="section section-ink" id="architecture">
          <div className="shell arch-grid">
            <div className="arch-copy">
              <p className="eyebrow eyebrow-light">ARCHITECTURE</p>
              <h2>
                从 App 到后台，
                <br />
                共用一条清晰的边界。
              </h2>
              <p className="section-intro section-intro-light">
                每个目录只做一件事：App 负责体验，contract 负责约定，services 负责业务，deploy 负责把东西送到线上。
              </p>

              <ul className="check-list">
                <li>
                  <Icon name="check" size={17} />
                  三端网络层只依赖契约，不依赖具体后端实现
                </li>
                <li>
                  <Icon name="check" size={17} />
                  Admin 与 API 同域部署，Nginx 统一收口
                </li>
                <li>
                  <Icon name="check" size={17} />
                  PostgreSQL 17、COS、Umami 都有生产落点
                </li>
              </ul>

              <a className="text-link text-link-light" href="#start">
                查看部署方式
                <Icon name="arrow" size={16} />
              </a>
            </div>

            <div className="stack-panel">
              <div className="stack-panel-head">
                <span className="stack-dots">
                  <i />
                  <i />
                  <i />
                </span>
                <span>crane-kit / workspace</span>
                <span className="stack-badge">STRUCTURE</span>
              </div>
              <div className="stack-rows">
                {stackRows.map((row) => (
                  <div className="stack-row" key={row.label}>
                    <code>{row.label}</code>
                    <span>{row.value}</span>
                    <small>{row.note}</small>
                  </div>
                ))}
              </div>
              <div className="stack-footer">
                <span className="status-light" />
                one contract, three native clients
              </div>
            </div>
          </div>
        </section>

        <section className="section" id="platforms">
          <div className="shell">
            <SectionHead
              eyebrow="PLATFORMS"
              title="三端都要，但不是三套写法。"
              intro="相同的页面职责，用各平台最自然的方式实现；相同的数据和状态，用同一套约定表达。"
            />

            <div className="platform-grid">
              {platforms.map((platform) => (
                <article className={`platform-card ${platform.accent}`} key={platform.name}>
                  <div className="platform-top">
                    <span className="platform-tag">{platform.tag}</span>
                    <span className="platform-version">{platform.version}</span>
                  </div>
                  <h3>{platform.name}</h3>
                  <p>{platform.body}</p>
                  <div className="platform-line" />
                  <span className="platform-native">NATIVE / FIRST-CLASS</span>
                </article>
              ))}
            </div>

            <div className="platform-note">
              <Icon name="spark" size={18} />
              <p>
                新应用从仓库克隆后只跑一次改名脚本，三端目录、Bundle ID、包名、target 和模块引用会一起更新。
              </p>
            </div>
          </div>
        </section>

        <section className="section start-section" id="start">
          <div className="shell">
            <SectionHead
              eyebrow="QUICK START"
              title="从克隆到跑起来，只差三条命令。"
              intro="不需要先读完整套源码。先把空壳跑起来，再按业务往里填。"
            />

            <div className="steps-grid">
              <article className="step-card">
                <span className="step-no">01</span>
                <h3>克隆并改名</h3>
                <p>复制仓库，去掉旧 Git 历史，跑一次改名脚本。</p>
                <pre>
                  <code>{`cp -R CraneStarter MyApp
cd MyApp && rm -rf .git
./scripts/bootstrap.sh MyApp com.example.myapp`}</code>
                </pre>
              </article>

              <article className="step-card">
                <span className="step-no">02</span>
                <h3>三端分别构建</h3>
                <p>用各平台熟悉的入口打开，先确认空壳能编译、能启动。</p>
                <pre>
                  <code>{`# iOS
xcodebuild -project apps/MyAppIOS \\
  -scheme MyAppIOS build

# Android
cd apps/MyAppAndroid
./gradlew :app:assembleDebug`}</code>
                </pre>
              </article>

              <article className="step-card">
                <span className="step-no">03</span>
                <h3>接上后端</h3>
                <p>启动 Gin 模板，改各端 AppConfig 里的 base URL，开始写第一个业务接口。</p>
                <pre>
                  <code>{`cd services/gin-template
go run ./cmd/server

# 然后访问
GET /api/v1/health`}</code>
                </pre>
              </article>
            </div>
          </div>
        </section>

        <section className="section admin-section">
          <div className="shell admin-panel">
            <div className="admin-copy">
              <p className="eyebrow">ADMIN INCLUDED</p>
              <h2>App 之外，运营后台也已经就位。</h2>
              <p className="section-intro">
                用户、内容、站点 Banner、版本策略、意见反馈和访问统计都在同一个 Admin 里。接口同域，登录即用。
              </p>

              <div className="admin-points">
                <span>
                  <Icon name="check" size={15} />
                  系统账号登录
                </span>
                <span>
                  <Icon name="check" size={15} />
                  文章与分类
                </span>
                <span>
                  <Icon name="check" size={15} />
                  Banner / UG 配置
                </span>
                <span>
                  <Icon name="check" size={15} />
                  Umami 访问统计
                </span>
              </div>

              <a className="btn btn-dark" href="/admin/">
                打开 Admin
                <Icon name="arrow" size={16} />
              </a>
            </div>

            <div className="admin-shot">
              <div className="admin-shot-bar">
                <span className="stack-dots">
                  <i />
                  <i />
                  <i />
                </span>
                <span>crane.aurvis.com.cn/admin</span>
                <span className="admin-live">
                  <i />
                  LIVE
                </span>
              </div>
              <Image
                src="/admin-dashboard.png"
                alt="CraneStarter Admin 后台仪表盘截图"
                width={1440}
                height={1000}
                loading="eager"
                className="admin-shot-img"
              />
            </div>
          </div>
        </section>

        <section className="cta-section">
          <div className="shell cta-inner">
            <div>
              <p className="eyebrow eyebrow-light">START FROM A CLEAN BASE</p>
              <h2>下一个 App，从一套干净的工程开始。</h2>
            </div>
            <div className="cta-actions">
              <a className="btn btn-paper btn-lg" href="#start">
                查看快速开始
                <Icon name="arrow" size={17} />
              </a>
              <a className="btn btn-ghost-light btn-lg" href="/admin/">
                进入 Admin
              </a>
            </div>
          </div>
        </section>
      </main>

      <footer className="site-footer">
        <div className="shell footer-top">
          <div className="footer-brand">
            <span className="brand-mark brand-mark-sm">
              <Image src="/crane-logo.jpg" alt="" width={36} height={36} />
            </span>
            <div>
              <strong>CraneStarter</strong>
              <p>原生多端 App 工程模板</p>
            </div>
          </div>

          <div className="footer-links">
            <a href="#capabilities">能力</a>
            <a href="#architecture">架构</a>
            <a href="#platforms">平台</a>
            <a href="#start">快速开始</a>
            <a href="/legal">合规文件</a>
            <a href="/admin/">Admin</a>
            <a href="https://github.com/ameng1024/CraneStarter" target="_blank" rel="noreferrer">
              GitHub
            </a>
          </div>
        </div>

        <div className="shell footer-bottom">
          <span>© 2026 CraneStarter. All rights reserved.</span>
          <span>iOS · Android · HarmonyOS · Go</span>
        </div>
      </footer>
    </div>
  );
}
