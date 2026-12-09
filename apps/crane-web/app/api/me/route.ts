import { cookies } from "next/headers";
import { NextResponse } from "next/server";

const COOKIE_NAME = "crane_session";

function apiBase() {
  return process.env.API_INTERNAL_BASE || process.env.API_PROXY_TARGET || "http://127.0.0.1:18080";
}

// GET /api/me —— 用 httpOnly Cookie 里的 token 换当前用户资料
export async function GET() {
  const store = await cookies();
  const token = store.get(COOKIE_NAME)?.value;
  if (!token) {
    return NextResponse.json({ ok: false, message: "未登录" }, { status: 401 });
  }

  try {
    const res = await fetch(`${apiBase()}/api/v1/account/profile`, {
      headers: { Authorization: `Bearer ${token}` },
      cache: "no-store",
    });
    const payload = (await res.json()) as {
      code: number;
      message: string;
      data?: unknown;
    };

    if (payload.code !== 0) {
      return NextResponse.json({ ok: false, message: payload.message || "登录已过期" }, { status: 401 });
    }
    return NextResponse.json({ ok: true, data: payload.data });
  } catch {
    return NextResponse.json({ ok: false, message: "服务暂时不可用" }, { status: 502 });
  }
}
