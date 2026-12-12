import { HttpClient } from './HttpClient';

/** 登录 / 注册返回体，与后端 dto.LoginResponse 对齐。 */
export interface AuthSession {
  token: string;
  user_id?: string;
  username?: string;
  nickname?: string;
  phone?: string;
  role?: string;
}

/** 发码结果；本地没配短信通道时后端会回 debug_code。 */
export interface CodeTicket {
  expires_in?: number;
  cooldown?: number;
  debug_code?: string;
}

/** 手机号验证码只用于登录；注册、找回的验证码由官网发。 */
export type PhoneScene = 'login' | 'login_register';

interface LoginPayload {
  type: string;
  audience: string;
  username?: string;
  phone?: string;
  password: string;
}

interface PhoneLoginPayload {
  agree: boolean;
  auto_register: boolean;
  phone: string;
  code: string;
}

interface PhoneCodePayload {
  phone: string;
  scene: string;
}

/**
 * 账号接口：密码登录、手机号验证码登录、注册、找回密码。
 * Token 落盘由 SessionStore 负责，这里只拼请求体。
 */
export class AuthRepository {
  private api: HttpClient;

  constructor(api: HttpClient) {
    this.api = api;
  }

  /** 手机端按普通用户登录，audience=web 才不会被后台的系统账号校验拦下。 */
  async login(account: string, password: string): Promise<AuthSession> {
    const payload: LoginPayload = {
      type: 'account',
      audience: 'web',
      password: password
    };
    if (AuthRepository.phoneIssue(account).length === 0) {
      payload.phone = account.trim();
    } else {
      payload.username = account.trim();
    }
    return await this.api.post<AuthSession>('/api/v1/auth/login', payload);
  }

  /** 手机号 + 验证码登录，验证码由 sendPhoneCode(...) 下发。 */
  async loginByPhone(phone: string, code: string, agreed: boolean): Promise<AuthSession> {
    const payload: PhoneLoginPayload = { agree: agreed, auto_register: true, phone: phone.trim(), code: code.trim() };
    return await this.api.post<AuthSession>('/api/v1/auth/phone/login', payload);
  }

  /** 登录和首次注册共享验证码。 */
  async sendPhoneCode(phone: string): Promise<CodeTicket> {
    const scene: PhoneScene = 'login_register';
    const payload: PhoneCodePayload = { phone: phone.trim(), scene: scene };
    return await this.api.post<CodeTicket>('/api/v1/auth/phone/code', payload);
  }

  /** 手机号注册的账号 username 是占位串，优先用昵称、其次手机号展示。 */
  static displayName(session: AuthSession): string {
    const nickname = session.nickname ?? '';
    if (nickname.length > 0) {
      return nickname;
    }
    const phone = session.phone ?? '';
    if (phone.length > 0) {
      return phone;
    }
    return session.username ?? '';
  }

  /** 国内手机号：11 位、1 开头、第二位 3–9，与后端 isPhone 一致。 */
  static phoneIssue(phone: string): string {
    const value = phone.trim();
    if (value.length === 0) {
      return '请填写手机号';
    }
    if (!/^1[3-9]\d{9}$/.test(value)) {
      return '请输入正确的 11 位手机号';
    }
    return '';
  }

  static codeIssue(code: string): string {
    const value = code.trim();
    if (!/^\d{6}$/.test(value)) {
      return '验证码为 6 位数字';
    }
    return '';
  }

  static passwordIssue(password: string): string {
    if (password.length < 8) {
      return '密码至少 8 位';
    }
    if (password.length > 64) {
      return '密码最长 64 位';
    }
    if (!/[A-Za-z]/.test(password) || !/\d/.test(password)) {
      return '密码需同时包含字母和数字';
    }
    return '';
  }

  static emailIssue(email: string): string {
    const value = email.trim();
    if (value.length === 0) {
      return '请填写邮箱';
    }
    if (!/^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(value)) {
      return '邮箱格式不正确';
    }
    return '';
  }
}
