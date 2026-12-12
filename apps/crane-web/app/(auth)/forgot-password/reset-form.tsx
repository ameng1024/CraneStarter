"use client";

import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { emailIssue, passwordIssue, postApi } from "../../lib/api-client";
import { codeLifetime, type EmailCode } from "../email-code";

export default function ResetForm() {
  const router = useRouter();
  const [step, setStep] = useState<"email" | "reset">("email");
  const [email, setEmail] = useState("");
  const [code, setCode] = useState("");
  const [password, setPassword] = useState("");
  const [confirm, setConfirm] = useState("");
  const [error, setError] = useState("");
  const [hint, setHint] = useState("");
  const [debugCode, setDebugCode] = useState("");
  const [cooldown, setCooldown] = useState(0);
  const [sending, setSending] = useState(false);
  const [submitting, setSubmitting] = useState(false);

  useEffect(() => {
    if (cooldown <= 0) return;
    const timer = setTimeout(() => setCooldown((value) => value - 1), 1000);
    return () => clearTimeout(timer);
  }, [cooldown]);

  async function sendCode(event?: React.FormEvent<HTMLFormElement>) {
    event?.preventDefault();
    setError("");
    setHint("");

    const issue = emailIssue(email);
    if (issue) {
      setError(issue);
      return;
    }

    setSending(true);
    const result = await postApi<EmailCode>("/api/v1/auth/password/code", {
      email: email.trim(),
      scene: "reset",
    });
    setSending(false);

    if (!result.ok) {
      setError(result.message);
      return;
    }

    setCooldown(result.data.cooldown || 60);
    const delivery = result.data.debug_code
      ? "当前为本地调试模式，未发送邮件。"
      : "如果该邮箱已绑定账号，请查收验证码邮件。";
    setHint(delivery + codeLifetime(result.data.expires_in));
    setDebugCode(result.data.debug_code || "");
    setStep("reset");
  }

  async function onSubmit(event: React.FormEvent<HTMLFormElement>) {
    event.preventDefault();
    setError("");

    if (!/^\d{6}$/.test(code.trim())) {
      setError("请输入 6 位数字验证码");
      return;
    }
    const issue = passwordIssue(password);
    if (issue) {
      setError(issue);
      return;
    }
    if (password !== confirm) {
      setError("两次输入的密码不一致");
      return;
    }

    setSubmitting(true);
    const result = await postApi<{ reset: boolean }>("/api/v1/auth/password/reset", {
      email: email.trim(),
      code: code.trim(),
      password,
    });
    setSubmitting(false);

    if (!result.ok) {
      setError(result.message);
      return;
    }
    router.replace("/login?reset=1");
  }

  return (
    <div className="auth-card">
      <div className="auth-card-head">
        <p className="auth-kicker">Reset password</p>
        <h1>找回密码</h1>
        <p className="auth-sub">
          {step === "email" ? "请输入账号绑定的邮箱，我们会向该邮箱发送验证码。" : "请输入邮件中的验证码，并设置新密码。"}
        </p>
      </div>

      {hint && <p role="status" className="auth-alert auth-alert-ok">{hint}</p>}
      {error && <p role="alert" className="auth-alert auth-alert-error">{error}</p>}
      {debugCode && (
        <p className="auth-debug">
          本地调试验证码：<strong>{debugCode}</strong>
          <span>（仅开发环境、未配置 SMTP 时返回）</span>
        </p>
      )}

      {step === "email" ? (
        <form className="auth-form" onSubmit={sendCode} noValidate>
          <label className="auth-field">
            <span>绑定邮箱</span>
            <input
              autoComplete="email"
              onChange={(e) => setEmail(e.target.value)}
              placeholder="you@example.com"
              type="email"
              value={email}
            />
          </label>

          <button className="auth-submit" disabled={sending} type="submit">
            {sending ? "发送中…" : "发送验证码"}
          </button>
        </form>
      ) : (
        <form className="auth-form" onSubmit={onSubmit} noValidate>
          <div className="auth-field">
            <span>绑定邮箱</span>
            <div className="auth-inline">
              <input aria-label="绑定邮箱" readOnly value={email} />
              <button
                className="auth-inline-btn"
                disabled={cooldown > 0 || sending}
                onClick={() => sendCode()}
                type="button"
              >
                {cooldown > 0 ? `${cooldown} 秒后重发` : "重新发送"}
              </button>
            </div>
          </div>

          <label className="auth-field">
            <span>验证码</span>
            <input
              autoComplete="one-time-code"
              inputMode="numeric"
              maxLength={6}
              onChange={(e) => setCode(e.target.value.replace(/\D/g, ""))}
              placeholder="6 位数字"
              value={code}
            />
          </label>

          <label className="auth-field">
            <span>新密码</span>
            <input
              autoComplete="new-password"
              onChange={(e) => setPassword(e.target.value)}
              placeholder="8–64 位，含字母和数字"
              type="password"
              value={password}
            />
          </label>

          <label className="auth-field">
            <span>确认新密码</span>
            <input
              autoComplete="new-password"
              onChange={(e) => setConfirm(e.target.value)}
              placeholder="再输入一次新密码"
              type="password"
              value={confirm}
            />
          </label>

          <button className="auth-submit" disabled={submitting} type="submit">
            {submitting ? "提交中…" : "重置密码"}
          </button>
        </form>
      )}

      <p className="auth-fineprint">
        想起密码了？
        <Link href="/login">返回登录</Link>
      </p>
    </div>
  );
}
