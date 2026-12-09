import Image from "next/image";
import Link from "next/link";
import type { ReactNode } from "react";

export default function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="auth-page">
      <header className="auth-header">
        <div className="shell auth-header-inner">
          <Link className="brand" href="/" aria-label="CraneStarter 首页">
            <span className="brand-mark">
              <Image src="/crane-logo.jpg" alt="" width={40} height={40} priority />
            </span>
            <span className="brand-name">CraneStarter</span>
          </Link>
          <Link className="auth-header-link" href="/">
            返回首页
          </Link>
        </div>
      </header>

      <main className="shell auth-shell">
        <aside className="auth-aside">
          <p className="eyebrow">Account</p>
          <h1>
            一个账号，
            <br />
            打通三端与后台。
          </h1>
          <p className="auth-aside-lead">
            CraneStarter 的账号体系跑在自己的 Go 服务上：注册、登录、找回密码全部走
            <code>/api/v1/auth</code>，不依赖第三方登录。
          </p>

          <ul className="auth-points">
            <li>
              <span>01</span>
              <div>
                <strong>密码加密存储</strong>
                <p>bcrypt cost 14，明文不落库、不进日志。</p>
              </div>
            </li>
            <li>
              <span>02</span>
              <div>
                <strong>验证码找回</strong>
                <p>6 位验证码 10 分钟有效，单邮箱限频，最多试 5 次。</p>
              </div>
            </li>
            <li>
              <span>03</span>
              <div>
                <strong>登录态隔离</strong>
                <p>官网与 Admin 分开签发登录态，普通用户进不了后台。</p>
              </div>
            </li>
          </ul>
        </aside>

        <section className="auth-panel">{children}</section>
      </main>

      <footer className="auth-footer">
        <div className="shell auth-footer-inner">
          <span>CraneStarter · 原生多端 App 工程模板</span>
          <span className="auth-footer-links">
            <Link href="/legal/user-agreement">用户协议</Link>
            <Link href="/legal/privacy-policy">隐私政策</Link>
          </span>
        </div>
      </footer>
    </div>
  );
}
