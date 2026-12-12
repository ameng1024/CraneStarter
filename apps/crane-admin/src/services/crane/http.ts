import { history, request } from '@umijs/max';

export const TOKEN_KEY = 'crane_token';

export type ApiEnvelope<T> = {
  code: number;
  message: string;
  data: T;
};

export const getToken = (): string => {
  if (typeof window === 'undefined') return '';
  return window.localStorage.getItem(TOKEN_KEY) || '';
};

export const setToken = (token: string) => {
  if (typeof window === 'undefined') return;
  window.localStorage.setItem(TOKEN_KEY, token);
};

export const clearToken = () => {
  if (typeof window === 'undefined') return;
  window.localStorage.removeItem(TOKEN_KEY);
};

export class ApiError extends Error {
  code: number;

  constructor(code: number, message: string) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
  }
}

type ApiRequestOptions = {
  method?: 'GET' | 'POST' | 'PUT' | 'PATCH' | 'DELETE';
  data?: unknown;
  params?: Record<string, unknown>;
  headers?: Record<string, string>;
  skipAuthRedirect?: boolean;
  [key: string]: unknown;
};

const redirectToLogin = () => {
  const { pathname, search, hash } = history.location;
  if (pathname.startsWith('/user/login')) return;
  history.replace(
    `/user/login?redirect=${encodeURIComponent(pathname + search + hash)}`,
  );
};

/**
 * 统一对接 Go 服务的 { code, message, data } 契约。
 * code === 0 视为成功，其余抛出 ApiError，由调用方或全局错误处理决定提示方式。
 */
export async function api<T>(
  url: string,
  options: ApiRequestOptions = {},
): Promise<T> {
  const { skipAuthRedirect, headers, ...rest } = options;
  const token = getToken();

  const expire = () => {
    if (!token || token !== getToken()) return;
    clearToken();
    if (!skipAuthRedirect) redirectToLogin();
  };

  const response = await request<ApiEnvelope<T>>(url, {
    ...rest,
    skipErrorHandler: true,
    headers: {
      ...(token ? { Authorization: `Bearer ${token}` } : {}),
      ...headers,
    },
  }).catch((error: { response?: { status?: number } }) => {
    if (error?.response?.status === 401) expire();
    throw error;
  });

  if (!response || typeof response.code !== 'number') {
    throw new ApiError(-1, '服务返回格式异常');
  }

  if (response.code !== 0) {
    if (response.code === 401) expire();
    throw new ApiError(response.code, response.message || '请求失败');
  }

  return response.data;
}

/** 把后端返回的相对资源地址补成可直接访问的地址（dev 走代理） */
export const resolveAssetUrl = (url?: string) => {
  if (!url) return '';
  return url;
};
