import { AppConfig, AppContainer, FileCache, formatBytes } from 'common';
import { CraneCard, DemoRow, InfoRow, SectionHeader, StatusPill } from '../components/Common';
import { SettingsCards } from '../components/SettingsCards';
import { NavArgsParam } from './Index';

/**
 * 能力页：一个页面、一套导航，分核心、导航、拓展三章。
 * 每个条目都能点进一个可运行的示例页，示例页的返回与结果回传都走同一条返回栈。
 */
@ComponentV2
export struct CapabilitiesPage {
  @Param pathStack: NavPathStack = new NavPathStack();
  @Param lastResult: string = '';
  @Event onResult: (value: string) => void = () => {
  };

  @Local cacheSize: string = '0 B';
  private container: AppContainer = AppContainer.get();

  aboutToAppear(): void {
    this.refreshCache();
  }

  private refreshCache(): void {
    FileCache.size().then((bytes: number) => {
      this.cacheSize = formatBytes(bytes);
    });
  }

  private environmentLabel(): Resource {
    return AppConfig.environment === 'release' ? $r('app.string.env_release') : $r('app.string.env_debug');
  }

  private loggedIn(): boolean {
    return this.container.session.token !== undefined;
  }

  private resultSubtitle(): ResourceStr {
    if (this.lastResult.length === 0) {
      return $r('app.string.demo_nav_result_empty');
    }
    return $r('app.string.demo_nav_result_value', this.lastResult);
  }

  private loginSubtitle(): Resource {
    return this.loggedIn() ? $r('app.string.status_logged_in') : $r('app.string.status_guest');
  }

  private openPathByName(name: string): void {
    this.pathStack.pushPathByName(name, '');
  }

  @Builder
  header() {
    Column({ space: 12 }) {
      Row({ space: 14 }) {
        Image($r('app.media.brand_mark'))
          .width(48)
          .height(48)
          .borderRadius(14)
        Column({ space: 3 }) {
          Text($r('app.string.playground_title'))
            .fontSize(32)
            .fontWeight(FontWeight.Bold)
            .fontColor($r('app.color.text_primary'))
          Text($r('app.string.playground_subtitle'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
        }
        .alignItems(HorizontalAlign.Start)
        .layoutWeight(1)
        StatusPill({ text: this.environmentLabel(), tint: $r('app.color.success') })
      }
      .width('100%')
      .alignItems(VerticalAlign.Center)
    }
    .width('100%')
    .margin({ top: 8 })
  }

  @Builder
  coreSection() {
    Column({ space: 10 }) {
      SectionHeader({ title: $r('app.string.section_core') })

      CraneCard() {
        InfoRow({ label: $r('app.string.label_version'), value: `${AppConfig.versionName} (${AppConfig.versionCode})` })
        Divider().color($r('app.color.divider'))
        InfoRow({ label: $r('app.string.label_bundle_id'), value: AppConfig.bundleName, mono: true })
        Divider().color($r('app.color.divider'))
        InfoRow({ label: $r('app.string.label_api_base'), value: AppConfig.apiBaseUrl, mono: true })
        Divider().color($r('app.color.divider'))
        InfoRow({ label: $r('app.string.label_cache'), value: this.cacheSize })
      }

      CraneCard() {
        DemoRow({
          icon: $r('sys.symbol.arrow_clockwise'),
          title: $r('app.string.demo_network_title'),
          subtitle: $r('app.string.demo_network_subtitle'),
          tint: $r('app.color.secondary'),
          tintBackground: $r('app.color.secondary_soft'),
          onTap: () => {
            this.openPathByName('network');
          }
        })
        Divider().color($r('app.color.divider')).margin({ left: 68 })
        DemoRow({
          icon: $r('sys.symbol.list_bullet'),
          title: $r('app.string.demo_paging_title'),
          subtitle: $r('app.string.demo_paging_subtitle'),
          tint: $r('app.color.accent'),
          tintBackground: $r('app.color.surface_muted'),
          onTap: () => {
            this.openPathByName('paging');
          }
        })
        Divider().color($r('app.color.divider')).margin({ left: 68 })
        DemoRow({
          icon: $r('sys.symbol.storagebox'),
          title: $r('app.string.demo_database_title'),
          subtitle: $r('app.string.demo_database_subtitle'),
          tint: $r('app.color.accent'),
          tintBackground: $r('app.color.surface_muted'),
          onTap: () => {
            this.openPathByName('database');
          }
        })
        Divider().color($r('app.color.divider')).margin({ left: 68 })
        DemoRow({
          icon: $r('sys.symbol.externaldrive'),
          title: $r('app.string.demo_storage_title'),
          subtitle: $r('app.string.demo_storage_subtitle'),
          tint: $r('app.color.success'),
          tintBackground: $r('app.color.secondary_soft'),
          onTap: () => {
            this.openPathByName('storage');
          }
        })
      }
    }
    .width('100%')
  }

  @Builder
  navigationSection() {
    Column({ space: 10 }) {
      SectionHeader({ title: $r('app.string.section_navigation') })

      CraneCard() {
        DemoRow({
          icon: $r('sys.symbol.rectangle_stack'),
          title: $r('app.string.demo_nav_args_title'),
          subtitle: $r('app.string.demo_nav_args_subtitle'),
          tint: $r('app.color.accent'),
          tintBackground: $r('app.color.surface_muted'),
          onTap: () => {
            this.pathStack.pushPathByName('navArgs', new NavArgsParam(1));
          }
        })
        Divider().color($r('app.color.divider')).margin({ left: 68 })
        DemoRow({
          icon: $r('sys.symbol.paperplane'),
          title: $r('app.string.demo_nav_result_title'),
          subtitle: this.resultSubtitle(),
          tint: $r('app.color.secondary'),
          tintBackground: $r('app.color.secondary_soft'),
          onTap: () => {
            this.pathStack.pushPathByName('navResult', '', (popInfo: PopInfo) => {
              this.onResult(popInfo.result as string);
            });
          }
        })
        Divider().color($r('app.color.divider')).margin({ left: 68 })
        DemoRow({
          icon: $r('sys.symbol.lock'),
          title: $r('app.string.demo_login_title'),
          subtitle: this.loginSubtitle(),
          tint: this.loggedIn() ? $r('app.color.success') : $r('app.color.warning'),
          tintBackground: $r('app.color.secondary_soft'),
          onTap: () => {
            this.openPathByName(this.loggedIn() ? 'member' : 'login');
          }
        })
      }
    }
    .width('100%')
  }

  @Builder
  extensionSection() {
    Column({ space: 10 }) {
      SectionHeader({ title: $r('app.string.section_extension') })

      // 拓展章第一行是屏幕适配示例，下面是和「我的 → 设置」共用的三张卡。
      CraneCard() {
        DemoRow({
          icon: $r('sys.symbol.square_grid_2x2'),
          title: $r('app.string.demo_screen_adapt_title'),
          subtitle: $r('app.string.demo_screen_adapt_subtitle'),
          tint: $r('app.color.secondary'),
          tintBackground: $r('app.color.secondary_soft'),
          onTap: () => {
            this.openPathByName('screenAdapt');
          }
        })
      }

      SettingsCards({
        settings: this.container.settings,
        cacheSize: this.cacheSize,
        onClearCache: () => {
          this.clearCache();
        }
      })
    }
    .width('100%')
  }

  private clearCache(): void {
    FileCache.clear().then(() => {
      this.refreshCache();
      this.getUIContext().getPromptAction().showToast({ message: $r('app.string.cache_cleared'), duration: 2000 });
    });
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        this.header()
        this.coreSection()
        this.navigationSection()
        this.extensionSection()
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
    .onAppear(() => {
      this.refreshCache();
    })
  }
}
