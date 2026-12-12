"use client";

import Link from "next/link";
import Agreement from "../agreement";
import { useRouter, useSearchParams } from "next/navigation";
import { useState } from "react";

import { postApi, saveSession } from "../../lib/api-client";

type LoginData = { token: string; username: string; role: string };

export default function LoginForm() {
  const router = useRouter();
  const params = useSearchParams();
  const [agree, setAgree] = useState(false);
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
    if (submitting || !agree) return;
    setError("");

    if (!account.trim() || !password) {
      setError("请填写账号和密码");
      return;
    }

    setSubmitting(true);
    const result = await postApi<LoginData>("/api/v1/auth/login", {
      type: "account",
      audience: "web",
      ...(/^1[3-9]\d{9}$/.test(account.trim()) ? { phone: account.trim() } : { username: account.trim() }),
      password,
    });
    setSubmitting(false);

    if (!result.ok) {
      setError(result.message);
      return;
    }
    if (!(await saveSession(result.data.token))) {
      setError("未能保存登录状态，请重新登录");
      return;
    }
    router.replace("/account");
  }

  return (
    <div className="auth-card">
      <div className="auth-card-head">
        <p className="auth-kicker">Welcome back</p>
        <h1>登录</h1>
        <p className="auth-sub">登录后可查看账号资料。管理员请前往 <a href="/admin/">管理后台</a>。</p>
      </div>

      {notice && <p role="status" className="auth-alert auth-alert-ok">{notice}</p>}
      {error && <p role="alert" className="auth-alert auth-alert-error">{error}</p>}

      <form className="auth-form" onSubmit={onSubmit} noValidate>
        <label className="auth-field">
          <span>用户名 / 手机号 / 邮箱</span>
          <input
            autoComplete="username"
            onChange={(e) => setAccount(e.target.value)}
            placeholder="请输入账号"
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

        <Agreement checked={agree} disabled={submitting} onChange={setAgree} />
        <button className="auth-submit" disabled={!agree || submitting} type="submit">
          {submitting ? "登录中…" : "登录"}
        </button>
      </form>
    </div>
  );
}
