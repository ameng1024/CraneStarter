import { api } from './http';

/** 操作审计 API，对应后端 /api/v1/system/audit-logs */
const BASE = '/api/v1/system';

export type AuditAction = 'create' | 'update' | 'delete' | 'login' | 'other';

export type AuditLog = {
  id: number;
  actor_id: string;
  actor_name: string;
  module: string;
  action: AuditAction;
  method: string;
  path: string;
  status_code: number;
  success: boolean;
  ip: string;
  user_agent: string;
  body: string;
  duration_ms: number;
  created_at: string;
};

export type AuditListParams = {
  page?: number;
  pageSize?: number;
  module?: string;
  action?: AuditAction;
  actor?: string;
  keyword?: string;
  start?: string;
  end?: string;
};

export type AuditListResult = {
  page: number;
  page_size: number;
  total: number;
  modules: string[];
  list: AuditLog[];
};

export const listAuditLogs = ({
  page,
  pageSize,
  module,
  action,
  actor,
  keyword,
  start,
  end,
}: AuditListParams) =>
  api<AuditListResult>(`${BASE}/audit-logs`, {
    params: {
      page,
      page_size: pageSize,
      module,
      action,
      actor,
      keyword,
      start,
      end,
    },
  });
