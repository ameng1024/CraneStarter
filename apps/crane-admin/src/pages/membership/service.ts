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
  points: '积分支付',
};

export const orderStatusLabels: Record<string, string> = {
  pending: '待支付',
  paid: '已支付',
  partially_refunded: '部分退款',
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
  points_price: number;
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
  points_price?: number;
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
  review_reason?: string;
  amount: number;
  points_cost: number;
  refunded_amount?: number;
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

// ---------------------------------------------------------------- 退款工单

const REFUND_BASE = '/api/v1/system/refunds';

export type RefundStatus = 'pending' | 'success' | 'failed' | 'canceled';

export const refundStatusLabels: Record<string, string> = {
  pending: '待渠道退款',
  success: '已退款',
  failed: '退款失败',
  canceled: '已撤销',
};

export type Refund = {
  id: number;
  refund_no: string;
  order_id: number;
  order_no: string;
  user_id: string;
  channel: string;
  amount: number;
  currency?: string;
  points_refund: number;
  reason: string;
  status: RefundStatus;
  channel_refund_no: string;
  operator_id: string;
  remark: string;
  finished_at: string | null;
  created_at: string;
  updated_at: string;
};

export type RefundSummary = {
  pending_count: number;
  refunded_amount: number;
  refunded_by_currency?: Record<string, number>;
  refunded_count: number;
};

export const listRefunds = (params: {
  page?: number;
  page_size?: number;
  status?: string;
  channel?: string;
  order_no?: string;
  keyword?: string;
}) => api<Page<Refund>>(REFUND_BASE, { params });

export const getRefundSummary = () => api<RefundSummary>(`${REFUND_BASE}/summary`);

export const createRefund = (data: {
  order_no: string;
  amount?: number;
  reason: string;
  remark?: string;
}) => api<Refund>(REFUND_BASE, { method: 'POST', data });

export const finishRefund = (
  refundNo: string,
  data: { success: boolean; channel_refund_no?: string; remark?: string },
) =>
  api<Refund>(`${REFUND_BASE}/${encodeURIComponent(refundNo)}/finish`, {
    method: 'POST',
    data,
  });

export const cancelRefund = (refundNo: string, reason?: string) =>
  api<Refund>(`${REFUND_BASE}/${encodeURIComponent(refundNo)}/cancel`, {
    method: 'POST',
    data: { remark: reason },
  });

// ---------------------------------------------------------------- 支付对账

const RECONCILE_BASE = '/api/v1/system/reconcile';

export type DiffType =
  | 'matched'
  | 'amount_mismatch'
  | 'status_mismatch'
  | 'missing_local'
  | 'missing_bill';

export const diffTypeLabels: Record<DiffType, string> = {
  matched: '一致',
  amount_mismatch: '金额不一致',
  status_mismatch: '状态不一致',
  missing_local: '本地缺单',
  missing_bill: '账单缺单',
};

export const diffTypeColors: Record<DiffType, string> = {
  matched: 'green',
  amount_mismatch: 'orange',
  status_mismatch: 'gold',
  missing_local: 'red',
  missing_bill: 'blue',
};

export type ReconcileBatch = {
  id: number;
  batch_no: string;
  channel: string;
  bill_date: string;
  file_name: string;
  total_count: number;
  total_amount: number;
  matched_amount?: number | null;
  matched_count: number;
  diff_count: number;
  created_by: string;
  created_at: string;
};

export type ReconcileItem = {
  id: number;
  batch_id: number;
  diff_type: DiffType;
  bill_order_no: string;
  bill_trade_no: string;
  bill_amount: number;
  bill_status: string;
  order_id: number | null;
  order_no: string;
  local_amount: number;
  local_status: string;
  note: string;
  created_at: string;
};

export const listBatches = (params: {
  page?: number;
  page_size?: number;
  channel?: string;
}) => api<Page<ReconcileBatch>>(`${RECONCILE_BASE}/batches`, { params });

export const importBill = (data: {
  channel: string;
  bill_date: string;
  file: File;
}) => {
  const formData = new FormData();
  formData.append('channel', data.channel);
  formData.append('bill_date', data.bill_date);
  formData.append('file', data.file);
  return api<ReconcileBatch>(`${RECONCILE_BASE}/batches`, {
    method: 'POST',
    data: formData,
  });
};

export const getBatch = (id: number, diffOnly?: boolean) =>
  api<{ batch: ReconcileBatch; items: ReconcileItem[] }>(
    `${RECONCILE_BASE}/batches/${id}`,
    { params: diffOnly ? { diff_only: 1 } : undefined },
  );

export const deleteBatch = (id: number) =>
  api<{ ok: boolean }>(`${RECONCILE_BASE}/batches/${id}`, { method: 'DELETE' });

// ---------------------------------------------------------------- 积分

export type PointsRule = {
  id?: number;
  enabled: boolean;
  earn_per_yuan: number;
  redeem_per_yuan: number;
  min_redeem: number;
};

export type PointsAccount = {
  id: number;
  user_id: string;
  balance: number;
  total_earned: number;
  total_spent: number;
  version: number;
  created_at: string;
  updated_at: string;
};

export type PointsTransaction = {
  id: number;
  user_id: string;
  type: 'earn' | 'spend' | 'refund' | 'adjust';
  change: number;
  balance_after: number;
  ref_type: string;
  ref_id: string;
  remark: string;
  operator_id: string;
  created_at: string;
};

export const pointsTypeLabels: Record<string, string> = {
  earn: '消费返积分',
  spend: '积分支付',
  refund: '退款退回',
  adjust: '人工调整',
};

export const listPointsAccounts = (params: {
  page?: number;
  page_size?: number;
  keyword?: string;
}) => api<Page<PointsAccount>>('/api/v1/system/points/accounts', { params });

export const listPointsTransactions = (params: {
  page?: number;
  page_size?: number;
  user_id?: string;
  type?: string;
  keyword?: string;
}) => api<Page<PointsTransaction>>('/api/v1/system/points/transactions', { params });

export const adjustPoints = (data: {
  user_id: string;
  change: number;
  reason: string;
}) => api<PointsAccount>('/api/v1/system/points/adjust', { method: 'POST', data });

export const getPointsRule = () => api<PointsRule>('/api/v1/system/points/rule');

export const updatePointsRule = (data: PointsRule) =>
  api<PointsRule>('/api/v1/system/points/rule', { method: 'PUT', data });
