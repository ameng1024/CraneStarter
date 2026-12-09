"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useState } from "react";

import {
  emailIssue,
  passwordIssue,
  postApi,
  saveSession,
  usernameIssue,
} from "../../lib/api-client";

type RegisterData = { token: string; username: string; role: string };

export default function RegisterForm() {
  const router = useRouter();
  const [username, setUsername] = useState("");
  const [email, setEmail] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [agree, setAgree] = useState(false);
  const [error, setError] = useState("");
  const [submitting, setSubmitting] = useState(false);

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    const issue =
      usernameIssue(username) || emailIssue(email) || passwordIssue(password);
    if (issue) {
      setError(issue);
      return;
    }
    if (password !== confirm) {
      setError("两次输入的密码不一致");
      return;
    }
    if (!agree) {
      setError("请先阅读并同意用户协议与隐私政策");
      return;
    }

    setSubmitting(true);
    const result = await postApi<RegisterData>("/api/v1/auth/register", {
      username: username.trim(),
      email: email.trim(),
      password,
      agree: true,
    });
    setSubmitting(false);

    if (!result.ok) {
      setError(result.message);
      return;
    }
    if (!(await saveSession(result.data.token))) {
      router.replace("/login?registered=1");
      return;
    }
    router.replace("/account");
  }

  return (
    <div className="auth-card">
      <div className="auth-card-head">
        <p className="auth-kicker">Create account</p>
        <h2>注册</h2>
        <p className="auth-sub">创建账号后会自动登录，之后可以在账户页查看资料。</p>
      </div>

      {error && <p className="auth-alert auth-alert-error">{error}</p>}

      <form className="auth-form" onSubmit={onSubmit} noValidate>
        <label className="auth-field">
          <span>用户名</span>
          <input
            autoComplete="username"
            onChange={(e) => setUsername(e.target.value)}
            placeholder="6–20 个字符，不含空格"
            value={username}
          />
        </label>

        <label className="auth-field">
          <span>邮箱</span>
          <input
            autoComplete="email"
            onChange={(e) => setEmail(e.target.value)}
            placeholder="you@example.com"
            type="email"
            value={email}
          />
        </label>

        <label className="auth-field">
          <span>密码</span>
          <input
            autoComplete="new-password"
            onChange={(e) => setPassword(e.target.value)}
            placeholder="至少 8 位，含字母和数字"
            type="password"
            value={password}
          />
        </label>

        <label className="auth-field">
          <span>确认密码</span>
          <input
            autoComplete="new-password"
            onChange={(e) => setConfirm(e.target.value)}
            placeholder="再输入一次密码"
            type="password"
            value={confirm}
          />
        </label>

        <label className="auth-check">
          <input
            checked={agree}
            onChange={(e) => setAgree(e.target.checked)}
            type="checkbox"
          />
          <span>
            我已阅读并同意
            <Link href="/legal/user-agreement">《用户协议》</Link>与
            <Link href="/legal/privacy-policy">《隐私政策》</Link>
          </span>
        </label>

        <button className="auth-submit" disabled={submitting} type="submit">
          {submitting ? "创建中…" : "创建账号"}
        </button>
      </form>

      <p className="auth-fineprint">
        已经有账号？
        <Link href="/login">直接登录</Link>
      </p>
    </div>
  );
}
