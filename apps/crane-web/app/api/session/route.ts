import { cookies } from "next/headers";
import { NextResponse } from "next/server";

const COOKIE_NAME = "crane_session";
const MAX_AGE = 60 * 60 * 24; // 与后端 JWT 有效期一致：24 小时

function apiBase() {
  return process.env.API_INTERNAL_BASE || process.env.API_PROXY_TARGET || "http://127.0.0.1:18080";
}

function cookieOptions() {
  return {
    httpOnly: true,
    sameSite: "lax" as const,
    secure: process.env.NODE_ENV === "production",
    path: "/",
    maxAge: MAX_AGE,
  };
}

// POST /api/session —— 登录成功后把 JWT 写进 httpOnly Cookie
export async function POST(request: Request) {
  let token = "";
  try {
    const body = (await request.json()) as { token?: string };
    token = typeof body.token === "string" ? body.token : "";
  } catch {
    return NextResponse.json({ ok: false, message: "请求格式错误" }, { status: 400 });
  }

  if (!token) {
    return NextResponse.json({ ok: false, message: "缺少登录凭证" }, { status: 400 });
  }

  const response = NextResponse.json({ ok: true });
  response.cookies.set(COOKIE_NAME, token, cookieOptions());
  return response;
}

// DELETE /api/session —— 退出登录
export async function DELETE() {
  const token = (await cookies()).get(COOKIE_NAME)?.value;
  if (token) {
    // Always expire the browser cookie even when the service is temporarily offline.
    try {
      await fetch(`${apiBase()}/api/v1/auth/logout`, {
        method: "POST",
        headers: { Authorization: `Bearer ${token}` },
        cache: "no-store",
        signal: AbortSignal.timeout(3500),
      });
    } catch {
      // The session will expire on the server by TTL.
    }
  }
  const response = NextResponse.json({ ok: true });
  response.cookies.set(COOKIE_NAME, "", { ...cookieOptions(), maxAge: 0 });
  return response;
}
