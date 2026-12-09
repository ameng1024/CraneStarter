import { AppConfig, AppContainer, FileCache, formatBytes, ManualUpdateOutcome } from 'common';
import { CraneCard, InfoRow, SectionHeader, SettingsRow } from '../components/Common';
import { SettingsCards } from '../components/SettingsCards';

/**
 * 设置：主题、语言、清除缓存三张卡与能力页拓展章节共用一份实现，
 * 下面再挂关于与开发者信息，调试构建才显示开发者卡。
 */
@ComponentV2
export struct SettingsPage {
  @Param pathStack: NavPathStack = new NavPathStack();

  @Local cacheSize: string = '0 B';
  private container: AppContainer = AppContainer.get();

  aboutToAppear(): void {
    FileCache.size().then((bytes: number) => {
      this.cacheSize = formatBytes(bytes);
    });
  }

  private clearCache(): void {
    FileCache.clear().then(() => {
      FileCache.size().then((bytes: number) => {
        this.cacheSize = formatBytes(bytes);
      });
      this.getUIContext().getPromptAction().showToast({ message: $r('app.string.cache_cleared'), duration: 2000 });
    });
  }

  private async checkUpdate(): Promise<void> {
    const outcome = await this.container.updates.check(true);
    if (outcome === ManualUpdateOutcome.UP_TO_DATE) {
      this.getUIContext().getPromptAction().showToast({
        message: $r('app.string.update_up_to_date'),
        duration: 2000
      });
    } else if (outcome === ManualUpdateOutcome.FAILED) {
      const detail = this.container.updates.manualError;
      this.getUIContext().getPromptAction().showToast({
        message: detail.length > 0 ? detail : $r('app.string.update_failed'),
        duration: 2000
      });
    }
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        SettingsCards({
          settings: this.container.settings,
          cacheSize: this.cacheSize,
          onClearCache: () => {
            this.clearCache();
          }
        })

        SectionHeader({ title: $r('app.string.settings_section_other') })

        CraneCard() {
          SettingsRow({
            icon: $r('sys.symbol.info_circle'),
            title: $r('app.string.settings_section_about'),
            subtitle: $r('app.string.settings_about_detail'),
            onTap: () => {
              this.pathStack.pushPathByName('about', '');
            }
          })
          Divider().color($r('app.color.divider'))
          SettingsRow({
            icon: $r('sys.symbol.arrow_clockwise'),
            title: $r('app.string.settings_check_update'),
            subtitle: this.container.updates.checking
              ? $r('app.string.settings_check_update_running')
              : `${AppConfig.versionName} (${AppConfig.versionCode})`,
            onTap: () => {
              this.checkUpdate();
            }
          })
        }

        if (AppConfig.environment === 'debug') {
          SectionHeader({ title: $r('app.string.settings_section_developer') })

          CraneCard() {
            InfoRow({ label: $r('app.string.settings_environment'), value: AppConfig.environment })
            Divider().color($r('app.color.divider'))
            InfoRow({ label: $r('app.string.label_version'), value: `${AppConfig.versionName} (${AppConfig.versionCode})` })
            Divider().color($r('app.color.divider'))
            InfoRow({ label: $r('app.string.label_bundle_id'), value: AppConfig.bundleName, mono: true })
            Divider().color($r('app.color.divider'))
            InfoRow({ label: $r('app.string.label_api_base'), value: AppConfig.apiBaseUrl, mono: true })
          }
        }
      }
      .width('100%')
      .padding({ left: 20, right: 20, top: 8, bottom: 24 })
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height('100%')
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
    .align(Alignment.Top)
  }
}
