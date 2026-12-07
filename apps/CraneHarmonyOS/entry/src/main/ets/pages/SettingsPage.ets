import { AppConfig, AppContainer, AppAppearance, AppLanguage, FileCache, formatBytes, SettingsStore } from 'common';
import { CraneCard, InfoRow, SectionHeader, SettingsRow } from '../components/Common';

@ComponentV2
export struct SettingsPage {
  @Param pathStack: NavPathStack = new NavPathStack();
  @Local cacheSize: string = '0 B';
  private settings: SettingsStore = AppContainer.get().settings;
  private languageOptions: SelectOption[] = [
    { value: $r('app.string.settings_language_system') },
    { value: $r('app.string.settings_language_chinese') },
    { value: $r('app.string.settings_language_english') }
  ];

  aboutToAppear(): void {
    this.refreshCache();
  }

  @Builder
  appearanceChip(title: ResourceStr, value: AppAppearance) {
    Text(title)
      .fontSize(13)
      .fontWeight(this.settings.appearance === value ? FontWeight.Medium : FontWeight.Normal)
      .fontColor(this.settings.appearance === value ? $r('app.color.on_accent') : $r('app.color.text_secondary'))
      .backgroundColor(this.settings.appearance === value ? $r('app.color.accent') : $r('app.color.surface_muted'))
      .borderRadius(10)
      .textAlign(TextAlign.Center)
      .padding({ top: 9, bottom: 9 })
      .layoutWeight(1)
      .onClick(() => {
        this.settings.setAppearance(value);
      })
  }

  build() {
    Scroll() {
      Column({ space: 12 }) {
        Text($r('app.string.settings_title'))
          .fontSize(30)
          .fontWeight(FontWeight.Bold)
          .fontColor($r('app.color.text_primary'))
          .width('100%')
          .margin({ top: 8, bottom: 6 })

        SectionHeader({ title: $r('app.string.settings_appearance') })

        CraneCard() {
          Row({ space: 8 }) {
            this.appearanceChip($r('app.string.settings_appearance_system'), AppAppearance.SYSTEM)
            this.appearanceChip($r('app.string.settings_appearance_light'), AppAppearance.LIGHT)
            this.appearanceChip($r('app.string.settings_appearance_dark'), AppAppearance.DARK)
          }
          .width('100%')
        }

        SectionHeader({ title: $r('app.string.settings_language') })

        CraneCard() {
          Row({ space: 12 }) {
            Column({ space: 3 }) {
              Text($r('app.string.settings_language'))
                .fontSize(16)
                .fontColor($r('app.color.text_primary'))
              Text($r('app.string.settings_language_hint'))
                .fontSize(12)
                .fontColor($r('app.color.text_tertiary'))
            }
            .alignItems(HorizontalAlign.Start)
            .layoutWeight(1)
            Select(this.languageOptions)
              .selected(this.languageIndex())
              .value(this.languageLabel())
              .font({ size: 13 })
              .fontColor($r('app.color.text_primary'))
              .backgroundColor($r('app.color.surface_muted'))
              .borderRadius(10)
              .selectedOptionBgColor($r('app.color.accent'))
              .selectedOptionFontColor($r('app.color.on_accent'))
              .optionBgColor($r('app.color.surface'))
              .optionFontColor($r('app.color.text_primary'))
              .menuBackgroundColor($r('app.color.surface'))
              .onSelect((index: number) => {
                const value = index === 0 ? AppLanguage.SYSTEM : index === 1 ? AppLanguage.CHINESE : AppLanguage.ENGLISH;
                this.settings.setLanguage(value);
                this.getUIContext().getPromptAction().showToast({ message: $r('app.string.language_restart_hint'), duration: 2000 });
              })
          }
          .width('100%')
        }

        SectionHeader({ title: $r('app.string.settings_storage') })

        CraneCard() {
          SettingsRow({
            icon: $r('sys.symbol.externaldrive'),
            title: $r('app.string.settings_clear_cache'),
            subtitle: `${this.cacheLabel()} · ${this.cacheSize}`,
            onTap: () => {
              this.confirmClearCache();
            }
          })
        }

        SectionHeader({ title: $r('app.string.settings_about') })

        CraneCard() {
          SettingsRow({
            icon: $r('sys.symbol.info_circle'),
            title: $r('app.string.settings_about'),
            subtitle: $r('app.string.settings_about_detail'),
            onTap: () => {
              this.pathStack.pushPathByName('about', null);
            }
          })
        }

        if (AppConfig.environment === 'debug') {
          SectionHeader({ title: $r('app.string.settings_developer') })

          CraneCard() {
            InfoRow({ label: $r('app.string.about_environment'), value: AppConfig.environment })
            Divider().color($r('app.color.divider'))
            InfoRow({ label: $r('app.string.about_version'), value: `${AppConfig.versionName} (${AppConfig.versionCode})` })
            Divider().color($r('app.color.divider'))
            InfoRow({ label: $r('app.string.about_api_base'), value: AppConfig.apiBaseUrl, mono: true })
          }
        }
      }
      .width('100%')
      .padding({ left: 20, right: 20, top: 8, bottom: 28 })
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height('100%')
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
  }

  private languageLabel(): ResourceStr {
    if (this.settings.language === AppLanguage.CHINESE) {
      return $r('app.string.settings_language_chinese');
    }
    if (this.settings.language === AppLanguage.ENGLISH) {
      return $r('app.string.settings_language_english');
    }
    return $r('app.string.settings_language_system');
  }

  private cacheLabel(): string {
    const context = this.getUIContext().getHostContext();
    return context?.resourceManager.getStringSync($r('app.string.label_cache').id) ?? '';
  }

  private languageIndex(): number {
    if (this.settings.language === AppLanguage.CHINESE) {
      return 1;
    }
    if (this.settings.language === AppLanguage.ENGLISH) {
      return 2;
    }
    return 0;
  }

  private async refreshCache(): Promise<void> {
    const bytes = await FileCache.size();
    this.cacheSize = formatBytes(bytes);
  }

  private confirmClearCache(): void {
    this.getUIContext().showAlertDialog({
      title: $r('app.string.settings_clear_cache'),
      message: $r('app.string.settings_clear_cache_detail'),
      autoCancel: true,
      alignment: DialogAlignment.Center,
      primaryButton: {
        value: $r('app.string.common_cancel'),
        action: () => {
        }
      },
      secondaryButton: {
        value: $r('app.string.common_clear'),
        fontColor: $r('app.color.accent'),
        action: () => {
          this.clearCache();
        }
      }
    });
  }

  private async clearCache(): Promise<void> {
    await FileCache.clear();
    await this.refreshCache();
    this.getUIContext().getPromptAction().showToast({ message: $r('app.string.cache_cleared'), duration: 2000 });
  }
}
