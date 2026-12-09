"use client";

import Image from "next/image";
import Link from "next/link";
import { useRouter } from "next/navigation";
import { useEffect, useState } from "react";

import { clearSession } from "../lib/api-client";

type Profile = {
  id: string;
  username: string;
  nickname: string;
  email: string;
  role: string;
  avatar: string;
  created_at: string;
};

export default function AccountView() {
  const router = useRouter();
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState("");
  const [leaving, setLeaving] = useState(false);

  useEffect(() => {
    let alive = true;
    (async () => {
      try {
        const res = await fetch("/api/me", { cache: "no-store" });
        if (res.status === 401) {
          router.replace("/login");
          return;
        }
        const payload = (await res.json()) as {
          ok: boolean;
          message?: string;
          data?: Profile;
        };
        if (!alive) return;
        if (!payload.ok || !payload.data) {
          setError(payload.message || "读取账号信息失败");
          return;
        }
        setProfile(payload.data);
      } catch {
        if (alive) setError("网络异常，请刷新重试");
      }
    })();
    return () => {
      alive = false;
    };
  }, [router]);

  async function onLogout() {
    setLeaving(true);
    await clearSession();
    router.replace("/login");
  }

  return (
    <div className="auth-page">
      <header className="auth-header">
        <div className="shell auth-header-inner">
          <Link className="brand" href="/" aria-label="CraneStarter 首页">
            <span className="brand-mark">
              <Image src="/crane-logo.jpg" alt="" width={40} height={40} />
            </span>
            <span className="brand-name">CraneStarter</span>
          </Link>
          <Link className="auth-header-link" href="/">
            返回首页
          </Link>
        </div>
      </header>

      <main className="shell account-main">
        <p className="eyebrow">My account</p>
        <h1 className="account-title">我的账号</h1>

        {error && <p className="auth-alert auth-alert-error">{error}</p>}

        {!profile && !error && <div className="account-card account-card-skeleton" />}

        {profile && (
          <section className="account-card">
            <div className="account-identity">
              <span className="account-avatar">
                {(profile.nickname || profile.username).slice(0, 1).toUpperCase()}
              </span>
              <div>
                <h2>{profile.nickname || profile.username}</h2>
                <p>@{profile.username}</p>
              </div>
              <span className="account-badge">
                {profile.role === "admin" ? "系统管理员" : "普通用户"}
              </span>
            </div>

            <dl className="account-rows">
              <div>
                <dt>邮箱</dt>
                <dd>{profile.email}</dd>
              </div>
              <div>
                <dt>账号 ID</dt>
                <dd className="account-mono">{profile.id}</dd>
              </div>
              <div>
                <dt>注册时间</dt>
                <dd>{formatDate(profile.created_at)}</dd>
              </div>
              <div>
                <dt>登录态</dt>
                <dd>已登录 · 24 小时内有效</dd>
              </div>
            </dl>

            <div className="account-actions">
              {profile.role === "admin" && (
                <a className="btn btn-dark" href="/admin/">
                  进入 Admin
                </a>
              )}
              <Link className="btn btn-outline" href="/forgot-password">
                修改密码
              </Link>
              <button className="btn btn-quiet" disabled={leaving} onClick={onLogout} type="button">
                {leaving ? "退出中…" : "退出登录"}
              </button>
            </div>
          </section>
        )}
      </main>
    </div>
  );
}

function formatDate(value: string) {
  if (!value) return "—";
  const date = new Date(value);
  if (Number.isNaN(date.getTime())) return value.slice(0, 10);
  return date.toLocaleDateString("zh-CN", {
    year: "numeric",
    month: "2-digit",
    day: "2-digit",
  });
}
