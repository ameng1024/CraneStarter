import { ConfigurationConstant } from '@kit.AbilityKit';
import { i18n } from '@kit.LocalizationKit';
import { GlobalContext } from './GlobalContext';
import { PreferencesStore } from './PreferencesStore';
import { AppLog } from './AppLog';

export enum AppAppearance {
  SYSTEM = 'system',
  LIGHT = 'light',
  DARK = 'dark'
}

export enum AppLanguage {
  SYSTEM = 'default',
  CHINESE = 'zh-Hans',
  ENGLISH = 'en'
}

/**
 * 外观与语言设置。@ObservedV2 + @Trace 让 V2 组件自动刷新。
 */
@ObservedV2
export class SettingsStore {
  private static readonly APPEARANCE_KEY: string = 'appearance';
  private static readonly LANGUAGE_KEY: string = 'language';
  private store: PreferencesStore;

  @Trace accent: string = 'blue';
  @Trace appearance: AppAppearance = AppAppearance.SYSTEM;
  @Trace language: AppLanguage = AppLanguage.SYSTEM;

  constructor(store: PreferencesStore) {
    this.store = store;
  }

  async load(): Promise<void> {
    this.accent = await this.store.getString('accent', 'blue');
    const savedAppearance = await this.store.getString(SettingsStore.APPEARANCE_KEY, AppAppearance.SYSTEM);
    if (savedAppearance === AppAppearance.LIGHT) {
      this.appearance = AppAppearance.LIGHT;
    } else if (savedAppearance === AppAppearance.DARK) {
      this.appearance = AppAppearance.DARK;
    } else {
      this.appearance = AppAppearance.SYSTEM;
    }

    const savedLanguage = await this.store.getString(SettingsStore.LANGUAGE_KEY, AppLanguage.SYSTEM);
    if (savedLanguage === AppLanguage.CHINESE) {
      this.language = AppLanguage.CHINESE;
    } else if (savedLanguage === AppLanguage.ENGLISH) {
      this.language = AppLanguage.ENGLISH;
    } else {
      this.language = AppLanguage.SYSTEM;
    }

    this.applyColorMode();
  }

  async setAccent(value: string): Promise<void> {
    this.accent = value;
    await this.store.putString('accent', value);
  }

  async setAppearance(value: AppAppearance): Promise<void> {
    this.appearance = value;
    await this.store.putString(SettingsStore.APPEARANCE_KEY, value);
    this.applyColorMode();
  }

  async setLanguage(value: AppLanguage): Promise<void> {
    this.language = value;
    await this.store.putString(SettingsStore.LANGUAGE_KEY, value);
    i18n.System.setAppPreferredLanguage(value);
  }

  private applyColorMode(): void {
    let mode = ConfigurationConstant.ColorMode.COLOR_MODE_NOT_SET;
    if (this.appearance === AppAppearance.LIGHT) {
      mode = ConfigurationConstant.ColorMode.COLOR_MODE_LIGHT;
    } else if (this.appearance === AppAppearance.DARK) {
      mode = ConfigurationConstant.ColorMode.COLOR_MODE_DARK;
    }
    try {
      GlobalContext.getContext().getApplicationContext().setColorMode(mode);
    } catch (error) {
      AppLog.warn(`setColorMode 失败: ${JSON.stringify(error)}`);
    }
  }
}
