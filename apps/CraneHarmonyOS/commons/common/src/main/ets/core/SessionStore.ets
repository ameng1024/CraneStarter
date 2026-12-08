import { PreferencesStore } from './PreferencesStore';

/**
 * 登录态存储。Token 仅落在应用沙箱 Preferences，不写日志。
 * @ObservedV2 + @Trace：登录/退出后，读过 token 的页面会自动刷新。
 */
@ObservedV2
export class SessionStore {
  private static readonly TOKEN_KEY: string = 'access_token';
  private store: PreferencesStore;
  @Trace token: string | undefined = undefined;

  constructor(store: PreferencesStore) {
    this.store = store;
  }

  async load(): Promise<void> {
    const saved = await this.store.getString(SessionStore.TOKEN_KEY, '');
    this.token = saved.length > 0 ? saved : undefined;
  }

  get isLoggedIn(): boolean {
    return this.token !== undefined;
  }

  async saveToken(token: string | undefined): Promise<void> {
    this.token = token;
    if (token === undefined || token.length === 0) {
      await this.store.remove(SessionStore.TOKEN_KEY);
      return;
    }
    await this.store.putString(SessionStore.TOKEN_KEY, token);
  }

  async clear(): Promise<void> {
    await this.saveToken(undefined);
  }
}
