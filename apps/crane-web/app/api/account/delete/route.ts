import { cookies } from "next/headers";
import { NextResponse } from "next/server";

const COOKIE_NAME = "crane_session";

function apiBase() {
  return process.env.API_INTERNAL_BASE || process.env.API_PROXY_TARGET || "http://127.0.0.1:18080";
}

// POST /api/account/delete —— 用 httpOnly Cookie 里的 token 调后端注销接口
export async function POST(request: Request) {
  const store = await cookies();
  const token = store.get(COOKIE_NAME)?.value;
  if (!token) {
    return NextResponse.json({ code: 401, message: "登录已过期，请重新登录" }, { status: 401 });
  }

  let body: unknown;
  try {
    body = await request.json();
  } catch {
    return NextResponse.json({ code: 400, message: "请求参数有误" }, { status: 400 });
  }

  try {
    const res = await fetch(`${apiBase()}/api/v1/account/delete`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        Authorization: `Bearer ${token}`,
      },
      body: JSON.stringify(body),
      cache: "no-store",
    });
    const payload = (await res.json()) as { code: number; message: string; data?: unknown };
    return NextResponse.json(payload, { status: res.status });
  } catch {
    return NextResponse.json({ code: 502, message: "服务暂时不可用" }, { status: 502 });
  }
}
