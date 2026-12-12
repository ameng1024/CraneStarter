import { api, clearToken, getToken, setToken } from './http';
import type {
  AccountOverview,
  AccountProfile,
  BindingItem,
  BindingProvider,
  NotificationItem,
} from './types';

const BASE = '/api/v1';

export type LoginPayload = {
  type?: 'account' | 'mobile';
  username?: string;
  password?: string;
  phone?: string;
  code?: string;
};

export type LoginResult = {
  token: string;
  user_id: string;
  username: string;
  role: 'admin' | 'user';
};

export async function login(payload: LoginPayload) {
  const data = await api<LoginResult>(`${BASE}/auth/login`, {
    method: 'POST',
    data: { type: 'account', ...payload },
    skipAuthRedirect: true,
  });
  setToken(data.token);
  return data;
}

/** 发送后台登录验证码；非 release 环境会直接回传 code 便于联调 */
export const sendLoginCode = (phone: string) =>
  api<{ phone: string; code?: string; expires_in: number }>(
    `${BASE}/auth/sms-code`,
    {
      method: 'POST',
      data: { phone },
      skipAuthRedirect: true,
    },
  );

export function logout() {
  if (!getToken()) return;
  // api reads the current credential synchronously. Never clear a newer login on completion.
  const pending = api(`${BASE}/auth/logout`, {
    method: 'POST',
    timeout: 3500,
    skipAuthRedirect: true,
  });
  clearToken();
  return pending.catch(() => undefined);
}

export const isLoggedIn = () => Boolean(getToken());

export const getAccountOverview = () =>
  api<AccountOverview>(`${BASE}/account/overview`);

export const getProfile = () => api<AccountProfile>(`${BASE}/account/profile`);

export type UpdateProfilePayload = Partial<
  Pick<
    AccountProfile,
    | 'nickname'
    | 'email'
    | 'signature'
    | 'title'
    | 'team'
    | 'province'
    | 'city'
    | 'address'
    | 'avatar'
    | 'tags'
  >
>;

export const updateProfile = (payload: UpdateProfilePayload) =>
  api<AccountProfile>(`${BASE}/account/profile`, {
    method: 'PUT',
    data: payload,
  });

export const changePassword = (oldPassword: string, newPassword: string) =>
  api<{ strength: string }>(`${BASE}/account/password`, {
    method: 'PUT',
    data: { old_password: oldPassword, new_password: newPassword },
    skipAuthRedirect: true,
  });

export const listBindings = () =>
  api<BindingItem[]>(`${BASE}/account/bindings`);

export const bindProvider = (payload: {
  provider: BindingProvider;
  phone?: string;
  code?: string;
  nickname?: string;
}) =>
  api<BindingItem>(`${BASE}/account/bindings`, {
    method: 'POST',
    data: payload,
  });

export const unbindProvider = (provider: BindingProvider) =>
  api<{ provider: string }>(`${BASE}/account/bindings/${provider}`, {
    method: 'DELETE',
  });

export const sendPhoneCode = (phone: string) =>
  api<{ phone: string; code: string; expires_in: number }>(
    `${BASE}/account/bindings/phone/code`,
    {
      method: 'POST',
      data: { phone },
    },
  );

export const listNotifications = () =>
  api<NotificationItem[]>(`${BASE}/account/notifications`);

export const updateNotifications = (items: NotificationItem[]) =>
  api<NotificationItem[]>(`${BASE}/account/notifications`, {
    method: 'PUT',
    data: { items },
  });

export const avatarUploadUrl = `${BASE}/account/avatar`;

export { getToken };
