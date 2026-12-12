import { PreferencesStore } from './PreferencesStore';

/**
 * 登录态存储。Token 仅落在应用沙箱 Preferences，不写日志。
 * @ObservedV2 + @Trace：登录/退出后，读过 token 的页面会自动刷新。
 */
@ObservedV2
export class SessionStore {
  private static readonly TOKEN_KEY: string = 'access_token';
  private static readonly NAME_KEY: string = 'display_name';
  private store: PreferencesStore;
  @Trace token: string | undefined = undefined;
  /** 登录后展示用的昵称 / 手机号；只用于界面，不参与鉴权。 */
  @Trace displayName: string | undefined = undefined;
  /** 服务端拒绝 Token（401）时置为 true，界面据此提示重新登录。 */
  @Trace expiredNotice: boolean = false;

  constructor(store: PreferencesStore) {
    this.store = store;
  }

  async load(): Promise<void> {
    const saved = await this.store.getString(SessionStore.TOKEN_KEY, '');
    this.token = saved.length > 0 ? saved : undefined;
    const name = await this.store.getString(SessionStore.NAME_KEY, '');
    this.displayName = name.length > 0 ? name : undefined;
  }

  get isLoggedIn(): boolean {
    return this.token !== undefined;
  }

  async saveToken(token: string | undefined, displayName?: string): Promise<void> {
    this.token = token;
    if (token) {
      this.expiredNotice = false;
    }
    if (displayName !== undefined) {
      const name = displayName.trim();
      this.displayName = name.length > 0 ? name : undefined;
      if (this.displayName === undefined) {
        await this.store.remove(SessionStore.NAME_KEY);
      } else {
        await this.store.putString(SessionStore.NAME_KEY, this.displayName);
      }
    }
    if (token === undefined || token.length === 0) {
      await this.store.remove(SessionStore.TOKEN_KEY);
      return;
    }
    await this.store.putString(SessionStore.TOKEN_KEY, token);
  }

  async rename(name: string): Promise<void> {
    this.displayName = name;
    await this.store.putString(SessionStore.NAME_KEY, name);
  }

  async clear(): Promise<void> {
    await this.saveToken(undefined, '');
  }

  /** 401：清登录态并留一条提示，由页面展示后调 dismissExpired。 */
  async expire(): Promise<void> {
    if (this.token === undefined) {
      return;
    }
    await this.clear();
    this.expiredNotice = true;
  }

  dismissExpired(): void {
    this.expiredNotice = false;
  }
}
