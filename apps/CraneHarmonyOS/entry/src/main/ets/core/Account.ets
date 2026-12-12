import { AppContainer } from 'common';
import { http } from '@kit.NetworkKit';

export interface Profile {
  username: string;
  nickname: string;
  email: string;
  phone: string;
  role: string;
  last_login_at?: string;
}

interface Security {
  phone: string;
  email: string;
  last_login_at?: string;
}

export interface Overview {
  profile: Profile;
  security: Security;
}

export interface Message {
  ticket_id?: string;
  id: string;
  title: string;
  created_at: string;
  read_at?: string;
  content?: string;
}

export interface Inbox {
  items: Message[];
  total: number;
  unread: number;
}

export class Account {
  static overview(): Promise<Overview> {
    return AppContainer.get().api.get<Overview>('/api/v1/account/overview');
  }

  static inbox(page: number, size: number = 20): Promise<Inbox> {
    const query: Record<string, string> = {
      'page': page.toString(), 'page_size': size.toString(), 'summary': 'true'
    };
    return AppContainer.get().api.get<Inbox>('/api/v1/messages', query);
  }

  static markRead(id?: string): Promise<void> {
    const path = id ? encodeURIComponent(id) + '/read' : 'read-all';
    const body: Record<string, string> = {};
    return AppContainer.get().api.acknowledge('/api/v1/messages/' + path, body, http.RequestMethod.PATCH);
  }
}
