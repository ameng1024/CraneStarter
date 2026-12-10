import { api } from '@/services/crane/http';

const BASE = '/api/v1/system/membership';

export type Page<T> = {
  page: number;
  page_size: number;
  total: number;
  list: T[];
};

export type PlanType = 'subscription' | 'one_time' | 'consumable';
export type SaleChannel = 'wechat' | 'alipay' | 'apple';

export const planTypeLabels: Record<PlanType, string> = {
  subscription: '自动续费',
  one_time: '一次性',
  consumable: '消耗型',
};

export const channelLabels: Record<string, string> = {
  wechat: '微信支付',
  alipay: '支付宝',
  apple: 'Apple 内购',
  admin: '后台发放',
  card: '卡密',
};

export const orderStatusLabels: Record<string, string> = {
  pending: '待支付',
  paid: '已支付',
  refunded: '已退款',
  canceled: '已取消',
  expired: '已超时',
};

export type Plan = {
  id: number;
  plan_key: string;
  name: string;
  description: string;
  original_price: number;
  sale_price: number;
  type: PlanType;
  duration_days: number;
  stack_strategy: 'append' | 'replace';
  available_channels: string[];
  entitlement_keys: string[];
  channel_skus: Record<string, string>;
  sort: number;
  is_active: boolean;
  created_at: string;
  updated_at: string;
};

export type PlanPayload = {
  plan_key?: string;
  name: string;
  description?: string;
  original_price: number;
  sale_price: number;
  type: PlanType;
  duration_days: number;
  stack_strategy?: 'append' | 'replace';
  available_channels: string[];
  entitlement_keys: string[];
  channel_skus: Record<string, string>;
  sort?: number;
  is_active?: boolean;
};

export type Entitlement = {
  id: number;
  key: string;
  name: string;
  description: string;
  is_active: boolean;
};

export type Order = {
  id: number;
  order_no: string;
  user_id: string;
  plan_key: string;
  title: string;
  channel: string;
  channel_trade_no: string;
  amount: number;
  currency: string;
  status: string;
  paid_at: string | null;
  refund_at: string | null;
  expire_at: string;
  created_at: string;
};

export type UserEntitlement = {
  id: number;
  user_id: string;
  entitlement_key: string;
  start_at: string;
  expire_at: string | null;
  source_channel: string;
  is_active: boolean;
};

export type EntitlementLog = {
  id: number;
  user_id: string;
  entitlement_key: string;
  action: string;
  old_expire_at: string | null;
  new_expire_at: string | null;
  source_channel: string;
  operator_id: string;
  remark: string;
  created_at: string;
};

export type Stats = {
  paid_orders: number;
  revenue: number;
  refunded: number;
  active_members: number;
  plan_count: number;
  unused_cards: number;
};

export type VoucherCard = {
  id: number;
  card_code: string;
  plan_key: string;
  batch_no: string;
  status: string;
  used_user_id: string;
  used_at: string | null;
  expire_at: string | null;
  created_at: string;
};

export const listPlans = () => api<{ list: Plan[] }>(`${BASE}/plans`);

export const createPlan = (data: PlanPayload) =>
  api<Plan>(`${BASE}/plans`, { method: 'POST', data });

export const updatePlan = (id: number, data: PlanPayload) =>
  api<Plan>(`${BASE}/plans/${id}`, { method: 'PUT', data });

export const deletePlan = (id: number) =>
  api<{ id: number }>(`${BASE}/plans/${id}`, { method: 'DELETE' });

export const listEntitlements = () =>
  api<{ list: Entitlement[] }>(`${BASE}/entitlements`);

export const createEntitlement = (data: {
  key: string;
  name: string;
  description?: string;
  is_active?: boolean;
}) =>
  api<Entitlement>(`${BASE}/entitlements`, {
    method: 'POST',
    data,
  });

export const updateEntitlement = (
  id: number,
  data: { name: string; description?: string; is_active?: boolean },
) =>
  api<Entitlement>(`${BASE}/entitlements/${id}`, { method: 'PUT', data });

export const deleteEntitlement = (id: number) =>
  api<{ id: number }>(`${BASE}/entitlements/${id}`, { method: 'DELETE' });

export const listOrders = (params: {
  page?: number;
  page_size?: number;
  user_id?: string;
  status?: string;
  channel?: string;
  order_no?: string;
}) => api<Page<Order>>(`${BASE}/orders`, { params });

export const getStats = () => api<Stats>(`${BASE}/stats`);

export const listUserEntitlements = (userId: string) =>
  api<{ list: UserEntitlement[] }>(
    `${BASE}/users/${encodeURIComponent(userId)}/entitlements`,
  );

export const grantEntitlement = (
  userId: string,
  data:
    | { plan_key: string; remark?: string }
    | { entitlement_key: string; days: number; remark?: string },
) =>
  api<{ list: UserEntitlement[] }>(
    `${BASE}/users/${encodeURIComponent(userId)}/entitlements/grant`,
    { method: 'POST', data },
  );

export const revokeEntitlement = (
  userId: string,
  data: { entitlement_key: string; remark?: string },
) =>
  api<{ list: UserEntitlement[] }>(
    `${BASE}/users/${encodeURIComponent(userId)}/entitlements/revoke`,
    { method: 'POST', data },
  );

export const setEntitlementActive = (
  userId: string,
  key: string,
  isActive: boolean,
) =>
  api<{ ok: boolean }>(
    `${BASE}/users/${encodeURIComponent(userId)}/entitlements/${encodeURIComponent(key)}`,
    { method: 'PATCH', data: { is_active: isActive } },
  );

export const listEntitlementLogs = (params: {
  page?: number;
  page_size?: number;
  user_id?: string;
}) => api<Page<EntitlementLog>>(`${BASE}/entitlement-logs`, { params });

export const listVouchers = (params: {
  page?: number;
  page_size?: number;
  batch_no?: string;
  status?: string;
}) => api<Page<VoucherCard>>(`${BASE}/vouchers`, { params });

export const createVouchers = (data: {
  plan_key: string;
  count: number;
  expire_days?: number;
  batch_no?: string;
}) => api<{ list: VoucherCard[] }>(`${BASE}/vouchers/batch`, { method: 'POST', data });

export const reconcileApple = () =>
  api<{ ok: boolean }>(`${BASE}/reconcile/apple`, { method: 'POST' });

export const yuan = (cents: number) => `¥${(cents / 100).toFixed(2)}`;
