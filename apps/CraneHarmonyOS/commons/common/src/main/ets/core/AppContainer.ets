import { AppConfig } from './AppConfig';
import { AuthRepository } from './AuthRepository';
import { AppUpdateRepository, AppUpdateStore } from './AppUpdate';
import { HttpClient } from './HttpClient';
import { PreferencesStore } from './PreferencesStore';
import { PresenceReporter } from './PresenceReporter';
import { SessionStore } from './SessionStore';
import { SettingsStore } from './SettingsStore';

/**
 * 依赖容器：EntryAbility.onCreate 初始化一次，页面按需取用。
 */
export class AppContainer {
  private static instance: AppContainer | undefined = undefined;

  readonly config: AppConfig = new AppConfig();
  readonly settings: SettingsStore;
  readonly session: SessionStore;
  readonly api: HttpClient;
  readonly auth: AuthRepository;
  readonly updates: AppUpdateStore;
  readonly preferences: PreferencesStore;
  readonly presence: PresenceReporter;

  private constructor(store: PreferencesStore) {
    this.preferences = store;
    this.settings = new SettingsStore(store);
    this.session = new SessionStore(store);
    this.api = new HttpClient(
      AppConfig.apiBaseUrl,
      async (): Promise<string | undefined> => this.session.token,
      (): void => {
        this.session.expire();
      }
    );
    this.auth = new AuthRepository(this.api);
    this.updates = new AppUpdateStore(new AppUpdateRepository(this.api));
    this.presence = new PresenceReporter(this.api, store, this.session);
  }

  static async bootstrap(store: PreferencesStore): Promise<AppContainer> {
    const container = new AppContainer(store);
    await container.session.load();
    await container.settings.load();
    await container.presence.init();
    AppContainer.instance = container;
    return container;
  }

  /** 退出登录：先让后台把本设备标离线，再清本地 Token。下线失败不阻塞退出。 */
  async signOut(): Promise<void> {
    await this.presence.offline();
    await this.session.clear();
  }

  static get(): AppContainer {
    if (AppContainer.instance === undefined) {
      throw new Error('AppContainer 尚未初始化');
    }
    return AppContainer.instance;
  }
}
