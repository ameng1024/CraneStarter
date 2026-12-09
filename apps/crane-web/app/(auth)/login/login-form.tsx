"use client";

import Link from "next/link";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";

import { postApi, saveSession } from "../../lib/api-client";

type LoginData = { token: string; username: string; role: string };

export default function LoginForm() {
  const router = useRouter();
  const params = useSearchParams();
  const [account, setAccount] = useState("");
  const [password, setPassword] = useState("");
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const notice =
    params.get("reset") === "1"
      ? "密码已重置，请用新密码登录"
      : params.get("registered") === "1"
        ? "账号已创建，请登录"
        : "";

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    if (!account.trim() || !password) {
      setError("请填写账号和密码");
      return;
    }

    setSubmitting(true);
    const result = await postApi<LoginData>("/api/v1/auth/login", {
      type: "account",
      audience: "web",
      username: account.trim(),
      password,
    });
    setSubmitting(false);

    if (!result.ok) {
      setError(result.message);
      return;
    }
    if (!(await saveSession(result.data.token))) {
      setError("登录成功但保存登录态失败，请重试");
      return;
    }
    router.replace("/account");
  }

  return (
    <div className="auth-card">
      <div className="auth-card-head">
        <p className="auth-kicker">Welcome back</p>
        <h2>登录</h2>
        <p className="auth-sub">用用户名或邮箱登录你的 CraneStarter 账号。</p>
      </div>

      {notice && <p className="auth-alert auth-alert-ok">{notice}</p>}
      {error && <p className="auth-alert auth-alert-error">{error}</p>}

      <form className="auth-form" onSubmit={onSubmit} noValidate>
        <label className="auth-field">
          <span>用户名 / 邮箱</span>
          <input
            autoComplete="username"
            autoFocus
            onChange={(e) => setAccount(e.target.value)}
            placeholder="ameng 或 you@example.com"
            value={account}
          />
        </label>

        <label className="auth-field">
          <span>密码</span>
          <input
            autoComplete="current-password"
            onChange={(e) => setPassword(e.target.value)}
            placeholder="请输入密码"
            type="password"
            value={password}
          />
        </label>

        <div className="auth-row-between">
          <Link className="auth-link" href="/forgot-password">
            忘记密码？
          </Link>
          <Link className="auth-link" href="/register">
            还没有账号？注册
          </Link>
        </div>

        <button className="auth-submit" disabled={submitting} type="submit">
          {submitting ? "登录中…" : "登录"}
        </button>
      </form>

      <p className="auth-fineprint">
        登录即表示同意
        <Link href="/legal/user-agreement">《用户协议》</Link>与
        <Link href="/legal/privacy-policy">《隐私政策》</Link>
      </p>
    </div>
  );
}
