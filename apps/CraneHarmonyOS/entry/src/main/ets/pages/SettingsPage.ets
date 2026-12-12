import { accentColor } from '../core/Accent';
import { AppAppearance, AppLanguage, AppConfig, AppContainer, FileCache, formatBytes, ManualUpdateOutcome } from 'common';
import { InfoRow } from '../components/Common';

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

  @Local picker: number = 0;
  @Local showing: boolean = false;
  @Local clearing: boolean = false;
  private appearance: AppAppearance[] = [AppAppearance.SYSTEM, AppAppearance.LIGHT, AppAppearance.DARK];
  private languages: AppLanguage[] = [AppLanguage.SYSTEM, AppLanguage.CHINESE, AppLanguage.ENGLISH];
  private accents: string[] = ['blue', 'green', 'red'];
  private colors: Resource[] = [$r('app.color.accent'), $r('app.color.accent_green'), $r('app.color.accent_red')];
  private titles: Resource[] = [$r('app.string.settings_night'), $r('app.string.settings_palette'),
    $r('app.string.settings_language')];
  private choices: Resource[][] = [
    [$r('app.string.settings_appearance_system'), $r('app.string.settings_appearance_light'), $r('app.string.settings_appearance_dark')],
    [$r('app.string.me_blue'), $r('app.string.me_green'), $r('app.string.me_red')],
    [$r('app.string.settings_language_system'), $r('app.string.settings_language_chinese'), $r('app.string.settings_language_english')]
  ];

  private selected(group: number): number {
    const settings = this.container.settings;
    return Math.max(0, group === 0 ? this.appearance.indexOf(settings.appearance) :
      group === 1 ? this.accents.indexOf(settings.accent) : this.languages.indexOf(settings.language));
  }

  private choose(index: number): void {
    this.showing = false;
    if (index === this.selected(this.picker)) {
      return;
    }
    const settings = this.container.settings;
    if (this.picker === 0) {
      void settings.setAppearance(this.appearance[index]);
    } else if (this.picker === 1) {
      void settings.setAccent(this.accents[index]);
    } else {
      settings.setLanguage(this.languages[index]).then(() => {
        this.getUIContext().getPromptAction().showToast({ message: $r('app.string.language_restart_hint') });
      });
    }
  }

  private async clearCache(): Promise<void> {
    if (this.clearing) {
      return;
    }
    const prompt = this.getUIContext().getPromptAction();
    const result = await prompt.showDialog({
      message: $r('app.string.me_clear'),
      buttons: [
        { text: $r('app.string.common_cancel'), color: $r('app.color.text_secondary') },
        { text: $r('app.string.common_confirm'), color: accentColor() }
      ]
    }).catch(() => undefined);
    if (result?.index !== 1 || this.clearing) {
      return;
    }
    this.clearing = true;
    try {
      await FileCache.clear();
      const left = await FileCache.size();
      this.cacheSize = formatBytes(left);
      prompt.showToast({ message: left ? $r('app.string.settings_clear_failed') : $r('app.string.cache_cleared') });
    } finally {
      this.clearing = false;
    }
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

  @Builder
  option(index: number) {
    Row({ space: 12 }) {
      if (this.picker === 1) {
        Circle().width(20).height(20).fill(this.colors[index])
      }
      Text(this.choices[this.picker][index]).fontSize(16).layoutWeight(1)
        .fontColor(this.selected(this.picker) === index ? accentColor() : $r('app.color.text_primary'))
      if (this.selected(this.picker) === index) {
        SymbolGlyph($r('sys.symbol.checkmark')).fontSize(20).fontColor([accentColor()])
      }
    }.width('100%').constraintSize({ minHeight: 54 }).padding({ left: 18, right: 18 })
      .accessibilitySelected(this.selected(this.picker) === index)
      .onClick(() => this.choose(index))
  }

  @Builder
  pickerSheet() {
    Column() {
      Text(this.titles[this.picker]).fontSize(19).fontWeight(FontWeight.Medium).margin({ bottom: 12 })
      this.option(0)
      this.option(1)
      this.option(2)
      Button($r('app.string.common_cancel'), { buttonStyle: ButtonStyleMode.NORMAL })
        .width('100%').fontColor(accentColor()).margin({ top: 14 }).onClick(() => { this.showing = false; })
    }.width('100%').padding({ left: 18, right: 18, bottom: 24, top: 22 })
  }

  @Builder
  heading(label: Resource) {
    Text(label).fontSize(14).fontWeight(FontWeight.Medium).fontColor($r('app.color.text_secondary'))
      .margin({ left: 12, top: 10 })
  }

  @Builder
  line() {
    Divider().strokeWidth(0.5).color($r('app.color.divider')).margin({ left: 54, right: 16 })
  }

  private open(route: string): void {
    if (route === 'night' || route === 'accent' || route === 'language') {
      this.picker = route === 'night' ? 0 : route === 'accent' ? 1 : 2;
      this.showing = true;
    } else if (route === 'cache') {
      void this.clearCache();
    } else if (route === 'update') {
      if (!this.container.updates.checking) {
        void this.checkUpdate();
      }
    } else {
      this.pathStack.pushPathByName(route, '');
    }
  }

  @Builder
  item(route: string, title: Resource, symbol: Resource, tint: ResourceColor, value: ResourceStr = '', busy: boolean = false) {
    Row({ space: 12 }) {
      if (route === 'about') {
        Image($r('app.media.brand_mark')).width(28).height(28).borderRadius(8)
      } else {
        Stack() {
          SymbolGlyph(symbol).fontSize(18).fontColor([Color.White])
        }.width(28).height(28).borderRadius(8).backgroundColor(tint)
      }
      Text(title).fontSize(16).fontColor($r('app.color.text_primary')).layoutWeight(1)
      if (route === 'accent') {
        Circle().width(18).height(18).fill(accentColor()).accessibilityText(this.choices[1][this.selected(1)])
      } else if (value !== '') {
        Text(value).fontSize(14).fontColor($r('app.color.text_secondary')).constraintSize({ maxWidth: '44%' })
      }
      if (busy) {
        LoadingProgress().width(16).height(16)
      } else {
        SymbolGlyph($r('sys.symbol.chevron_right')).fontSize(14).fontColor([$r('app.color.text_tertiary')])
      }
    }.width('100%').constraintSize({ minHeight: 56 })
      .padding({ left: 14, right: 14, top: 10, bottom: 10 })
      .accessibilityGroup(true).enabled(!busy).onClick(() => this.open(route))
  }

  build() {
    Scroll() {
      Column({ space: 10 }) {
        Column() {
          this.item('security', $r('app.string.me_security'), $r('sys.symbol.lock'), '#3474DA')
        }.groupStyle()

        this.heading($r('app.string.settings_display'))
        Column() {
          this.item('night', this.titles[0], $r('sys.symbol.moon'), '#5856A7', this.choices[0][this.selected(0)])
          this.line()
          this.item('accent', this.titles[1], $r('sys.symbol.paintpalette'), '#D75C59')
          this.line()
          this.item('language', this.titles[2], $r('sys.symbol.translate_square'), '#267EAD', this.choices[2][this.selected(2)])
        }.groupStyle()

        this.heading($r('app.string.settings_general'))
        Column() {
          this.item('cache', $r('app.string.extension_clear_cache'), $r('sys.symbol.trash'), '#738092', this.cacheSize, this.clearing)
          this.line()
          this.item('feedback', $r('app.string.profile_service_feedback'), $r('sys.symbol.envelope'), '#168B72')
          this.line()
          this.item('help', $r('app.string.profile_service_help'), $r('sys.symbol.questionmark_circle'), '#D98926')
          this.line()
          this.item('guide', $r('app.string.me_guide'), $r('sys.symbol.book'), '#5272BD')
          this.line()
          this.item('update', $r('app.string.settings_check_update'), $r('sys.symbol.arrow_up_circle'), '#2675D8',
            this.container.updates.checking ? $r('app.string.settings_check_update_running') : AppConfig.versionName,
            this.container.updates.checking)
          this.line()
          this.item('about', $r('app.string.profile_service_about'), $r('sys.symbol.info_circle'), '#3474DA')
        }.groupStyle()

        if (AppConfig.environment === 'debug') {
          this.heading($r('app.string.settings_section_developer'))
          Column() {
            InfoRow({ label: $r('app.string.settings_environment'), value: AppConfig.environment })
            Divider().color($r('app.color.divider'))
            InfoRow({ label: $r('app.string.label_api_base'), value: AppConfig.apiBaseUrl, mono: true })
            Divider().color($r('app.color.divider'))
            InfoRow({ label: $r('app.string.label_bundle_id'), value: AppConfig.bundleName, mono: true })
          }.groupStyle().padding(14)
        }
      }.width('100%').padding({ left: 16, right: 16, top: 8, bottom: 24 })
        .alignItems(HorizontalAlign.Start)
    }.width('100%').height('100%').scrollBar(BarState.Off)
      .backgroundColor($r('app.color.background')).align(Alignment.Top)
      .bindSheet($$this.showing, this.pickerSheet(), { height: SheetSize.FIT_CONTENT, dragBar: true, showClose: false })
  }
}

@Extend(Column)
function groupStyle() {
  .width('100%').backgroundColor($r('app.color.surface')).borderRadius(18)
  .border({ width: 0.7, color: $r('app.color.divider') }).clip(true)
}
