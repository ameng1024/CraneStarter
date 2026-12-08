import { AppConfig } from './AppConfig';
import { HttpClient } from './HttpClient';
import { PreferencesStore } from './PreferencesStore';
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
  readonly preferences: PreferencesStore;

  private constructor(store: PreferencesStore) {
    this.preferences = store;
    this.settings = new SettingsStore(store);
    this.session = new SessionStore(store);
    this.api = new HttpClient(AppConfig.apiBaseUrl, async (): Promise<string | undefined> => this.session.token);
  }

  static async bootstrap(store: PreferencesStore): Promise<AppContainer> {
    const container = new AppContainer(store);
    await container.session.load();
    await container.settings.load();
    AppContainer.instance = container;
    return container;
  }

  static get(): AppContainer {
    if (AppContainer.instance === undefined) {
      throw new Error('AppContainer 尚未初始化');
    }
    return AppContainer.instance;
  }
}
