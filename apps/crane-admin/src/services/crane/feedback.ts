import { api } from './http';

const BASE = '/api/v1';

export type FeedbackKind =
  | '功能建议'
  | '内容纠错'
  | '产品体验'
  | '账号问题'
  | '其他';

export type FeedbackSource =
  | 'web'
  | 'ios'
  | 'android'
  | 'harmonyos'
  | 'miniapp'
  | 'desktop';

export type FeedbackStatus = 'pending' | 'done';

export type Feedback = {
  id: string;
  kind: FeedbackKind;
  content: string;
  images: string[];
  contact: string;
  source: FeedbackSource;
  status: FeedbackStatus;
  waiting_user?: boolean;
  user_id: string;
  user_name: string;
  user_avatar: string;
  admin_note: string;
  handled_by: string;
  handled_at: string;
  created_at: string;
  updated_at: string;
};

export type FeedbackListParams = {
  page?: number;
  pageSize?: number;
  status?: FeedbackStatus | 'staff' | 'user';
  kind?: FeedbackKind;
  source?: FeedbackSource;
  keyword?: string;
};

export type FeedbackListResult = {
  page: number;
  page_size: number;
  total: number;
  pending_count: number;
  waiting_staff?: number;
  done_count: number;
  list: Feedback[];
};

export const listFeedbacks = ({
  page = 1,
  pageSize = 20,
  status,
  kind,
  source,
  keyword,
}: FeedbackListParams) =>
  api<FeedbackListResult>(`${BASE}/system/feedbacks`, {
    method: 'GET',
    params: {
      page,
      page_size: pageSize,
      ...(status ? { status } : {}),
      ...(kind ? { kind } : {}),
      ...(source ? { source } : {}),
      ...(keyword ? { keyword } : {}),
    },
  });

export const getFeedback = (id: string) =>
  api<Feedback>(`${BASE}/system/feedbacks/${id}`);

export const handleFeedback = (id: string, adminNote?: string, lastReplyId?: number) =>
  api<Feedback>(`${BASE}/system/feedbacks/${id}`, {
    method: 'PATCH',
    data: {
      status: 'done',
      last_reply_id: lastReplyId,
      ...(adminNote ? { admin_note: adminNote } : {}),
    },
  });
