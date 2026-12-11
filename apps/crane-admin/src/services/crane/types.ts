export type ProfileTag = {
  key: string;
  label: string;
};

// rbac 允许自定义角色 code，这里保留统一字符串类型
export type AccountRole = 'admin' | 'user' | (string & {});

export type AccountProfile = {
  id: string;
  username: string;
  role: AccountRole;
  nickname: string;
  email: string;
  phone: string;
  avatar: string;
  signature: string;
  title: string;
  team: string;
  province: string;
  city: string;
  address: string;
  tags: ProfileTag[];
  created_at: string;
  updated_at: string;
};

export type BindingProvider = 'wechat' | 'phone' | 'qq';

export type BindingItem = {
  provider: BindingProvider;
  title: string;
  description: string;
  bound: boolean;
  account: string;
  nickname: string;
  avatar: string;
  bound_at: string;
};

export type NotificationItem = {
  key: string;
  title: string;
  enabled: boolean;
};

export type SecurityOverview = {
  password_strength: 'strong' | 'medium' | 'weak';
  phone_bound: boolean;
  phone: string;
  email: string;
  last_login_at: string;
  last_login_ip: string;
};

export type AccountOverview = {
  profile: AccountProfile;
  bindings: BindingItem[];
  notifications: NotificationItem[];
  security: SecurityOverview;
};
