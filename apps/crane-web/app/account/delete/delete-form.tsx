"use client";

import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { clearSession, postApi } from "../../lib/api-client";

export default function DeleteAccountForm() {
  const router = useRouter();
  const [currentName, setCurrentName] = useState("");
  const [confirmName, setConfirmName] = useState("");
  const [password, setPassword] = useState("");
  const [agreed, setAgreed] = useState(false);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [done, setDone] = useState(false);

  useEffect(() => {
    let alive = true;
    (async () => {
      const res = await fetch("/api/me", { cache: "no-store" });
      if (res.status === 401) {
        router.replace("/login");
        return;
      }
      const payload = (await res.json()) as { ok: boolean; data?: { username: string } };
      if (alive && payload.ok && payload.data) {
        setCurrentName(payload.data.username);
      }
    })();
    return () => {
      alive = false;
    };
  }, [router]);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    if (!confirmName.trim()) {
      setError("请输入当前用户名以确认");
      return;
    }
    if (!password) {
      setError("请输入当前密码");
      return;
    }
    if (!agreed) {
      setError("请先勾选确认，表示你了解注销后无法恢复");
      return;
    }

    setSubmitting(true);
    const result = await postApi<{ deleted: boolean }>("/api/account/delete", {
      confirm_name: confirmName.trim(),
      password,
    });
    setSubmitting(false);

    if (!result.ok) {
      setError(result.message);
      return;
    }
    await clearSession();
    setDone(true);
  }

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

      <main className="shell delete-main">
        {done ? (
          <section className="auth-card delete-card">
            <div className="auth-card-head">
              <p className="auth-kicker">Account deleted</p>
              <h2>账号已注销</h2>
              <p className="auth-sub">
                账号资料已删除，登录态已退出。用户名与邮箱已释放，可以重新注册。
              </p>
            </div>
            <Link className="auth-submit delete-back" href="/">
              返回首页
            </Link>
          </section>
        ) : (
          <section className="auth-card delete-card">
            <div className="auth-card-head">
              <p className="auth-kicker">Delete account</p>
              <h2>注销账号</h2>
              <p className="auth-sub">
                {currentName ? `当前账号：${currentName}` : "正在确认登录状态…"}
              </p>
            </div>

            <ul className="delete-points">
              <li>账号资料、登录态和个人设置会被删除，注销后无法恢复。</li>
              <li>已提交的意见反馈会保留，但不再关联你的账号。</li>
              <li>原用户名和邮箱会被释放，之后可以重新注册。</li>
            </ul>

            {error && <p className="auth-alert auth-alert-error">{error}</p>}

            <form className="auth-form" onSubmit={onSubmit} noValidate>
              <label className="auth-field">
                <span>输入用户名确认</span>
                <input
                  autoComplete="off"
                  onChange={(e) => setConfirmName(e.target.value)}
                  placeholder={currentName || "当前用户名"}
                  value={confirmName}
                />
              </label>

              <label className="auth-field">
                <span>当前密码</span>
                <input
                  autoComplete="current-password"
                  onChange={(e) => setPassword(e.target.value)}
                  placeholder="用于确认是你本人操作"
                  type="password"
                  value={password}
                />
              </label>

              <label className="auth-check">
                <input
                  checked={agreed}
                  onChange={(e) => setAgreed(e.target.checked)}
                  type="checkbox"
                />
                <span>我已了解注销后账号无法恢复，并确认继续。</span>
              </label>

              <button className="auth-submit delete-submit" disabled={submitting} type="submit">
                {submitting ? "注销中…" : "确认注销账号"}
              </button>
            </form>

            <p className="auth-fineprint">
              改变主意了？
              <Link href="/account">返回账号页</Link>
            </p>
          </section>
        )}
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
