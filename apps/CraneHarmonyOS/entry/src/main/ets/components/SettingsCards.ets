import { AppAppearance, AppLanguage, SettingsStore } from 'common';
import { CraneCard, SettingsRow } from './Common';

/**
 * 主题、语言、清除缓存三张卡：能力页的拓展章节与「我的 → 设置」共用这一份实现。
 * 改一处，两个入口同时生效。
 */
@ComponentV2
export struct SettingsCards {
  @Require @Param settings: SettingsStore;
  @Param cacheSize: string = '0 B';
  @Event onClearCache: () => void = () => {
  };

  private languageOptions: SelectOption[] = [
    { value: $r('app.string.language_system') },
    { value: $r('app.string.language_chinese') },
    { value: $r('app.string.language_english') }
  ];

  @Builder
  appearanceChip(title: ResourceStr, value: AppAppearance) {
    Text(title)
      .fontSize(13)
      .fontWeight(this.settings.appearance === value ? FontWeight.Medium : FontWeight.Normal)
      .fontColor(this.settings.appearance === value ? $r('app.color.on_accent') : $r('app.color.text_secondary'))
      .backgroundColor(this.settings.appearance === value ? $r('app.color.accent') : $r('app.color.surface_muted'))
      .borderRadius(11)
      .textAlign(TextAlign.Center)
      .padding({ top: 10, bottom: 10 })
      .layoutWeight(1)
      .onClick(() => {
        this.settings.setAppearance(value);
      })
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

  private languageLabel(): ResourceStr {
    if (this.settings.language === AppLanguage.CHINESE) {
      return $r('app.string.language_chinese');
    }
    if (this.settings.language === AppLanguage.ENGLISH) {
      return $r('app.string.language_english');
    }
    return $r('app.string.language_system');
  }

  build() {
    Column({ space: 10 }) {
      CraneCard() {
        Text($r('app.string.extension_theme'))
          .fontSize(16)
          .fontColor($r('app.color.text_primary'))
          .width('100%')
        Text($r('app.string.settings_theme_hint'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')
          .margin({ top: 3 })
        Row({ space: 8 }) {
          this.appearanceChip($r('app.string.appearance_system'), AppAppearance.SYSTEM)
          this.appearanceChip($r('app.string.appearance_light'), AppAppearance.LIGHT)
          this.appearanceChip($r('app.string.appearance_dark'), AppAppearance.DARK)
        }
        .width('100%')
        .margin({ top: 12 })
      }

      CraneCard() {
        Row({ space: 12 }) {
          Column({ space: 3 }) {
            Text($r('app.string.extension_language'))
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
              const value = index === 1 ? AppLanguage.CHINESE : index === 2 ? AppLanguage.ENGLISH : AppLanguage.SYSTEM;
              this.settings.setLanguage(value);
              this.getUIContext().getPromptAction().showToast({
                message: $r('app.string.language_restart_hint'),
                duration: 2000
              });
            })
        }
        .width('100%')
        .alignItems(VerticalAlign.Center)
      }

      CraneCard() {
        SettingsRow({
          icon: $r('sys.symbol.trash'),
          title: $r('app.string.extension_clear_cache'),
          subtitle: $r('app.string.demo_clear_cache_subtitle'),
          tint: $r('app.color.warning'),
          showChevron: false,
          trailingText: this.cacheSize,
          onTap: () => {
            this.onClearCache();
          }
        })
      }
    }
    .width('100%')
  }
}
