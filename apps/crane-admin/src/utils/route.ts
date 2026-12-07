export const ADMIN_BASE = '/admin';

/** 去掉 Admin 的部署前缀，得到 Umi 路由内部的 path。 */
export function stripAdminBase(path: string): string {
  if (!path) return '/';
  if (path === ADMIN_BASE) return '/';
  if (path.startsWith(`${ADMIN_BASE}/`)) {
    return path.slice(ADMIN_BASE.length);
  }
  return path;
}

export function normalizeRoutePath(path: string): string {
  return stripAdminBase(path).replace(/\/+$/, '') || '/';
}

export function isLoginRoute(path: string): boolean {
  return normalizeRoutePath(path) === '/user/login';
}
