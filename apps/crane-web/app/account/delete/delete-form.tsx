"use client";

import { AccountFooter, PageHeader } from "../../site";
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
      try {
        const res = await fetch("/api/me", { cache: "no-store" });
        if (!alive) return;
        if (res.status === 401) {
          router.replace("/login");
          return;
        }
        const payload = (await res.json()) as { ok: boolean; data?: { username: string } };
        if (!alive) return;
        if (payload.ok && payload.data?.username) {
          setCurrentName(payload.data.username);
        } else {
          setError("无法读取当前账号，请返回账号页后重试");
        }
      } catch {
        if (alive) setError("无法加载账号资料，请检查网络后刷新页面");
      }
    })();
    return () => {
      alive = false;
    };
  }, [router]);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (!currentName || submitting) return;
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
      setError("请勾选下方确认框，确认你了解注销的后果");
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
      <PageHeader />

      <main className="shell delete-main">
        {done ? (
          <section className="auth-card delete-card">
            <div className="auth-card-head">
              <p className="auth-kicker">Account deleted</p>
              <h1>账号已注销</h1>
              <p className="auth-sub">
                原用户名和邮箱可用于重新注册。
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
              <h1>注销账号</h1>
              <p className="auth-sub">
                {currentName ? `当前账号：${currentName}` : !error && "正在确认登录状态…"}
              </p>
            </div>

            <ul className="delete-points">
              <li>注销后无法再使用这个账号登录，也无法恢复账号。</li>
              <li>账号绑定关系会解除。已提交的意见反馈会保留。</li>
              <li>原用户名和邮箱会被释放，之后可以重新注册。</li>
            </ul>

            {error && <p role="alert" className="auth-alert auth-alert-error">{error}</p>}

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

              <button className="auth-submit delete-submit" disabled={!currentName || submitting} type="submit">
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

      <AccountFooter />
    </div>
  );
}
