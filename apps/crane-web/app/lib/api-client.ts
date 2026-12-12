// 官网账号相关的前端请求封装：统一走同源 /api/v1，登录态放 httpOnly Cookie
export type ApiResult<T> = { ok: true; data: T } | { ok: false; message: string };

type Envelope<T> = { code: number; message: string; data?: T };

export async function postApi<T>(
  path: string,
  body: Record<string, unknown>,
): Promise<ApiResult<T>> {
  try {
    const res = await fetch(path, {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify(body),
    });
    const payload = (await res.json()) as Envelope<T>;
    if (payload.code !== 0) {
      return { ok: false, message: payload.message || "请求失败，请稍后再试" };
    }
    return { ok: true, data: payload.data as T };
  } catch {
    return { ok: false, message: "网络异常，请检查网络后重试" };
  }
}

// 把后端签发的 token 交给 Next 路由，写入 httpOnly Cookie
export async function saveSession(token: string): Promise<boolean> {
  if (!token) return false;
  try {
    const res = await fetch("/api/session", {
      method: "POST",
      headers: { "Content-Type": "application/json" },
      body: JSON.stringify({ token }),
    });
    return res.ok;
  } catch {
    return false;
  }
}

export async function clearSession(): Promise<boolean> {
  try {
    return (await fetch("/api/session", { method: "DELETE" })).ok;
  } catch {
    return false;
  }
}

// 与后端 isStrongPassword 对齐：至少 8 位，同时含字母和数字
export function passwordIssue(password: string): string | null {
  if (password.length < 8) return "密码至少 8 位";
  if (password.length > 64) return "密码最长 64 位";
  if (!/[A-Za-z]/.test(password) || !/\d/.test(password)) {
    return "密码需同时包含字母和数字";
  }
  return null;
}

export function emailIssue(email: string): string | null {
  if (!email.trim()) return "请填写邮箱";
  if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(email.trim())) return "邮箱格式不正确";
  return null;
}

export function usernameIssue(username: string): string | null {
  const value = username.trim();
  if (value.length < 6) return "用户名至少 6 个字符";
  if (value.length > 20) return "用户名最长 20 个字符";
  if (/\s/.test(value)) return "用户名不能包含空格";
  return null;
}
