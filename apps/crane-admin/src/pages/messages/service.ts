import { api } from '@/services/crane/http';

const adminPath = '/api/v1/system/messages';

export type MessageKind = 'message' | 'announcement';
export type Audience = 'all' | 'selected';
export type Channel = 'email' | 'sms';
export type Channels = Record<Channel, boolean>;

export type Message = {
  id: string;
  kind: MessageKind;
  audience: Audience;
  title: string;
  content: string;
  created_by: string;
  created_at: string;
};

export type DeliveryCount = {
  channel: Channel;
  status:
    | 'pending'
    | 'sending'
    | 'submitted'
    | 'skipped'
    | 'failed'
    | 'unknown';
  count: number;
};
export type Publication = Message & {
  recipient_count: number;
  read_count: number;
  deliveries: DeliveryCount[];
};

type Page<T> = { items: T[]; total: number };
export const pageSize = 20;

export const listPublications = (page: number) =>
  api<Page<Publication>>(adminPath, { params: { page, page_size: pageSize } });

export const getChannels = () => api<Channels>(`${adminPath}/channels`);

export const publishMessage = (
  data: Pick<Message, 'id' | 'kind' | 'audience' | 'title' | 'content'> & {
    user_ids: string[];
    channels: Channels;
  },
) =>
  api<{ id: string; recipient_count: number }>(adminPath, {
    method: 'POST',
    data,
  });

export type Template = {
  id: string;
  name: string;
  title: string;
  content: string;
  email: boolean;
  sms: boolean;
};
export const templatesPath = `${adminPath}/templates`;
export const templatesQuery = {
  queryKey: ['message-templates'],
  queryFn: () => api<Template[]>(templatesPath),
};
export type Delivery = Pick<DeliveryCount, 'channel' | 'status'> & {
  title: string;
  updated_at: string;
  verification?: 'received' | 'undelivered' | '';
  verified_at?: string;
  reason?: string;
  user_id: string;
  message_id: string;
};
export const deliveries = (
  page: number,
  channel?: string,
  status?: string,
  review?: boolean,
) =>
  api<Page<Delivery> & { counts: DeliveryCount[] }>(`${adminPath}/deliveries`, {
    params: { page, channel, status, review },
  });

export function verifyDelivery(
  row: Delivery,
  result: 'received' | 'undelivered',
) {
  const { message_id, user_id, channel } = row;
  return api(`${adminPath}/deliveries/verify`, {
    method: 'POST',
    data: { message_id, user_id, channel, result },
  });
}

export const isAutomatic = (id: string) =>
  id === 'ticket-reply' || id === 'ticket-closed';
