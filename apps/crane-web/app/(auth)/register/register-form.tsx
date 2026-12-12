"use client";

import Link from "next/link";
import Agreement from "../agreement";
import { codeLifetime, type EmailCode } from "../email-code";
import { useRouter } from "next/navigation";
import { useEffect, useRef, useState } from "react";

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
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [agree, setAgree] = useState(false);
  const [error, setError] = useState("");
  const [notice, setNotice] = useState("");
  const [submitting, setSubmitting] = useState(false);
  const [sending, setSending] = useState(false);
  const [cooldown, setCooldown] = useState(0);
  const timer = useRef<ReturnType<typeof setInterval> | null>(null);

  // 验证码倒计时，和邮箱找回密码保持同一套 60 秒节奏
  useEffect(() => {
    if (cooldown <= 0) {
      if (timer.current) clearInterval(timer.current);
      timer.current = null;
      return;
    }
    timer.current = setInterval(() => {
      setCooldown((value) => (value <= 1 ? 0 : value - 1));
    }, 1000);
    return () => {
      if (timer.current) clearInterval(timer.current);
    };
  }, [cooldown]);

  async function onSendCode() {
    if (!agree || sending || submitting || cooldown > 0) return;
    setError("");
    setNotice("");
    const issue = emailIssue(email);
    if (issue) {
      setError(issue);
      return;
    }
    setSending(true);
    const result = await postApi<EmailCode>(
      "/api/v1/auth/password/code",
      { email: email.trim(), scene: "register" },
    );
    setSending(false);
    if (!result.ok) {
      setError(result.message);
      return;
    }
    setCooldown(result.data.cooldown || 60);
    const delivery = result.data.debug_code
      ? "当前为本地调试模式，未发送邮件。"
      : `请查收发送至 ${email.trim()} 的邮件。`;
    setNotice(delivery + codeLifetime(result.data.expires_in));
  }

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    if (submitting || !agree) return;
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
    if (!/^\d{6}$/.test(code)) {
      setError("请输入邮箱收到的 6 位验证码");
      return;
    }
    setSubmitting(true);
    const result = await postApi<RegisterData>("/api/v1/auth/register", {
      username: username.trim(),
      email: email.trim(),
      password,
      code,
      agree,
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
        <h1>注册</h1>
        <p className="auth-sub">
          请先勾选下方协议，再获取邮箱验证码。注册成功后将自动登录。
        </p>
      </div>

      {error && <p role="alert" className="auth-alert auth-alert-error">{error}</p>}
      {notice && (
        <p role="status" className="auth-alert auth-alert-ok">{notice}</p>
      )}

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
          <span>邮箱验证码</span>
          <div className="auth-inline">
            <input
              autoComplete="one-time-code"
              inputMode="numeric"
              maxLength={6}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
              placeholder="6 位数字"
              value={code}
            />
            <button
              className="auth-inline-btn"
              disabled={!agree || sending || submitting || cooldown > 0}
              onClick={onSendCode}
              type="button"
            >
              {cooldown > 0 ? `${cooldown} 秒后重发` : sending ? "发送中…" : "发送验证码"}
            </button>
          </div>
        </label>

        <label className="auth-field">
          <span>密码</span>
          <input
            autoComplete="new-password"
            onChange={(e) => setPassword(e.target.value)}
            placeholder="8–64 位，含字母和数字"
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

        <Agreement checked={agree} disabled={submitting || sending} onChange={setAgree} />
        <button className="auth-submit" disabled={!agree || submitting} type="submit">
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
