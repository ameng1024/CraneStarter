import { preferences } from '@kit.ArkData';
import { GlobalContext } from './GlobalContext';

/**
 * Preferences 的薄封装：统一异步读写并立即落盘。
 */
export class PreferencesStore {
  private static readonly STORE_NAME: string = 'crane_preferences';
  private store: preferences.Preferences;

  private constructor(store: preferences.Preferences) {
    this.store = store;
  }

  static async create(): Promise<PreferencesStore> {
    const store = await preferences.getPreferences(GlobalContext.getContext(), PreferencesStore.STORE_NAME);
    return new PreferencesStore(store);
  }

  async getString(key: string, defaultValue: string): Promise<string> {
    const value = this.store.getSync(key, defaultValue);
    return typeof value === 'string' ? value : defaultValue;
  }

  async putString(key: string, value: string): Promise<void> {
    await this.store.put(key, value);
    await this.store.flush();
  }

  async remove(key: string): Promise<void> {
    await this.store.delete(key);
    await this.store.flush();
  }
}
