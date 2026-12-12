import { http } from '@kit.NetworkKit';
import { BusinessError } from '@kit.BasicServicesKit';
import { AppLog } from './AppLog';

export interface ApiEnvelope<T> {
  code: number;
  message: string;
  data?: T;
}

export class ApiError extends Error {
  readonly code: number;
  readonly retryable: boolean;

  constructor(message: string, code: number = -1, retryable: boolean = false) {
    super(message);
    this.name = 'ApiError';
    this.code = code;
    this.retryable = retryable;
  }
}

export type TokenProvider = () => Promise<string | undefined>;

/**
 * 统一 HTTP 客户端：自动拼 baseUrl、注入 Bearer Token、解码 {code,message,data}。
 * 业务 code !== 0 一律抛 ApiError，调用方只处理成功分支。
 */
export class HttpClient {
  private readonly baseUrl: string;
  private readonly tokenProvider: TokenProvider;
  /** 401 统一出口：带 Token 仍被拒时清登录态并提示，业务层不用各写一遍。 */
  private readonly onUnauthorized?: (token: string) => Promise<void>;

  constructor(baseUrl: string, tokenProvider: TokenProvider, onUnauthorized?: (token: string) => Promise<void>) {
    this.baseUrl = baseUrl;
    this.tokenProvider = tokenProvider;
    this.onUnauthorized = onUnauthorized;
  }

  async get<T>(path: string, query?: Record<string, string>): Promise<T> {
    return this.request<T>(http.RequestMethod.GET, path, query, undefined);
  }

  async post<T>(path: string, body: object): Promise<T> {
    return this.request<T>(http.RequestMethod.POST, path, undefined, JSON.stringify(body));
  }

  async postExit(path: string, body: object, previous: string): Promise<void> {
    await this.request<object>(http.RequestMethod.POST, path, undefined, JSON.stringify(body), previous);
  }

  async put<T>(path: string, body: object): Promise<T> {
    return this.request<T>(http.RequestMethod.PUT, path, undefined, JSON.stringify(body));
  }

  async delete<T>(path: string): Promise<T> {
    return this.request<T>(http.RequestMethod.DELETE, path, undefined, undefined);
  }

  async acknowledge(path: string, body: object, method: http.RequestMethod = http.RequestMethod.POST): Promise<void> {
    await this.request<object>(method, path, undefined, JSON.stringify(body), undefined, true);
  }

  private async request<T>(
    method: http.RequestMethod,
    path: string,
    query: Record<string, string> | undefined,
    body: string | undefined,
    previous?: string,
    ack: boolean = false
  ): Promise<T> {
    const client = http.createHttp();
    try {
      const headers: Record<string, string> = {
        'Accept': 'application/json',
        'Content-Type': 'application/json'
      };
      const token = previous ?? await this.tokenProvider();
      const hadToken = token !== undefined && token.length > 0;
      if (hadToken) {
        headers['Authorization'] = `Bearer ${token}`;
      }

      const response = await client.request(this.buildUrl(path, query), {
        method: method,
        header: headers,
        extraData: body,
        connectTimeout: previous ? 3500 : 15000,
        readTimeout: previous ? 3500 : 30000,
        expectDataType: http.HttpDataType.STRING
      });

      if (response.responseCode === 401) {
        // 只有带着 Token 还被拒才是登录态失效；登录接口 401 是账号密码错误。
        if (token && this.onUnauthorized !== undefined) {
          await this.onUnauthorized(token);
        }
        throw new ApiError('登录状态已失效，请重新登录', 401, false);
      }
      if (response.responseCode < 200 || response.responseCode >= 300) {
        throw new ApiError(`HTTP ${response.responseCode}`, response.responseCode, response.responseCode >= 500);
      }

      const text = typeof response.result === 'string' ? response.result : JSON.stringify(response.result);
      const envelope = JSON.parse(text) as ApiEnvelope<T>;
      if (envelope.code === 401 && token && this.onUnauthorized !== undefined) {
        await this.onUnauthorized(token);
      }
      if (envelope.code !== 0) {
        throw new ApiError(envelope.message, envelope.code, false);
      }
      if (ack) {
        return envelope.data as T;
      }
      if (envelope.data === undefined) {
        throw new ApiError('响应缺少 data 字段', -1, false);
      }
      return envelope.data;
    } catch (error) {
      if (error instanceof ApiError) {
        throw error;
      }
      const businessError = error as BusinessError;
      AppLog.error(`请求失败 ${method} ${path}: ${businessError.message}`);
      throw new ApiError(businessError.message.length > 0 ? businessError.message : '网络连接失败', -1, true);
    } finally {
      client.destroy();
    }
  }

  private buildUrl(path: string, query?: Record<string, string>): string {
    const normalizedPath = path.startsWith('/') ? path : `/${path}`;
    const base = `${this.baseUrl}${normalizedPath}`;
    if (query === undefined) {
      return base;
    }
    const keys = Object.keys(query);
    if (keys.length === 0) {
      return base;
    }
    const parts: string[] = [];
    for (let i = 0; i < keys.length; i++) {
      const key = keys[i];
      parts.push(`${encodeURIComponent(key)}=${encodeURIComponent(query[key])}`);
    }
    return `${base}?${parts.join('&')}`;
  }
}
