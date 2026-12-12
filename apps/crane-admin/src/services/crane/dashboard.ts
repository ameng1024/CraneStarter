import { api } from './http';

/** 业务看板 API，对应后端 /api/v1/system/dashboard/overview */
export type DashboardTrendPoint = {
  date: string;
  new_users: number;
  revenue: number;
  paid_orders: number;
};

export type DashboardPlanMetric = {
  plan_key: string;
  title: string;
  paid_orders: number;
  revenue: number;
};

export type DashboardOverview = {
  generated_at: string;
  online: number | null;
  users: {
    total: number;
    new_today: number;
    new_7d: number;
    new_30d: number;
  };
  revenue: {
    currencies?: { currency: string; gross: number; refunded: number; net: number }[] | null;
    points_orders?: number;
    total: number;
    last_30d: number;
    paid_orders: number;
    orders_30d: number;
    paying_users: number;
    conversion_rate: number;
    arppu: number;
  };
  trend: DashboardTrendPoint[];
  plans: DashboardPlanMetric[];
};

export const getDashboardOverview = () =>
  api<DashboardOverview>('/api/v1/system/dashboard/overview');
