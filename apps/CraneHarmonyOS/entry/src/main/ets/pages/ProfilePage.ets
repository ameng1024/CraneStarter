import { AppConfig, AppContainer } from 'common';
import { CraneCard, DocumentRow, SettingsRow, StatusPill } from '../components/Common';

/**
 * 我的：可直接上线的个人信息页。
 * 未登录点账号卡去登录，登录后同位置展示昵称与状态；服务入口只放真实可用的页面。
 */
@ComponentV2
export struct ProfilePage {
  @Param pathStack: NavPathStack = new NavPathStack();
  private container: AppContainer = AppContainer.get();

  private loggedIn(): boolean {
    return this.container.session.token !== undefined;
  }

  private signOut(): void {
    this.container.signOut().then(() => {
      this.getUIContext().getPromptAction().showToast({ message: $r('app.string.profile_sign_out'), duration: 1500 });
    });
  }

  @Builder
  accountCard() {
    CraneCard() {
      Row({ space: 15 }) {
        Image($r('app.media.brand_mark'))
          .width(56)
          .height(56)
          .borderRadius(16)
          .opacity(this.loggedIn() ? 1 : 0.92)

        Column({ space: 5 }) {
          Row({ space: 8 }) {
            Text(this.loggedIn() ? $r('app.string.profile_name_signed_in') : $r('app.string.profile_name_guest'))
              .fontSize(18)
              .fontWeight(FontWeight.Medium)
              .fontColor($r('app.color.text_primary'))
              .maxLines(1)
              .textOverflow({ overflow: TextOverflow.Ellipsis })
            if (this.loggedIn()) {
              StatusPill({ text: $r('app.string.status_logged_in'), tint: $r('app.color.success') })
            }
          }
          .alignItems(VerticalAlign.Center)

          Text(this.loggedIn() ? $r('app.string.profile_hint_signed_in') : $r('app.string.profile_hint_guest'))
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
        }
        .alignItems(HorizontalAlign.Start)
        .layoutWeight(1)

        if (!this.loggedIn()) {
          SymbolGlyph($r('sys.symbol.chevron_right'))
            .fontSize(16)
            .fontColor([$r('app.color.text_tertiary')])
        }
      }
      .width('100%')
      .alignItems(VerticalAlign.Center)
      .onClick(() => {
        if (!this.loggedIn()) {
          this.pathStack.pushPathByName('login', '');
        }
      })
    }
  }

  build() {
    Scroll() {
      Column({ space: 20 }) {
        Column({ space: 4 }) {
          Text($r('app.string.profile_title'))
            .fontSize(32)
            .fontWeight(FontWeight.Bold)
            .fontColor($r('app.color.text_primary'))
            .width('100%')
          Text($r('app.string.profile_subtitle'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
            .width('100%')
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)
        .margin({ top: 8 })

        if (this.container.session.expiredNotice) {
          Row({ space: 12 }) {
            Text($r('app.string.auth_session_expired'))
              .fontSize(14)
              .fontColor($r('app.color.danger'))
              .layoutWeight(1)
            Text($r('app.string.auth_session_expired_action'))
              .fontSize(14)
              .fontColor($r('app.color.danger'))
              .onClick(() => {
                this.container.session.dismissExpired();
              })
          }
          .width('100%')
          .padding({ left: 16, right: 16, top: 12, bottom: 12 })
          .backgroundColor($r('app.color.danger_soft'))
          .borderRadius(14)
        }

        this.accountCard()

        CraneCard() {
          DocumentRow({
            icon: $r('sys.symbol.gearshape'),
            title: $r('app.string.profile_service_settings'),
            tint: $r('app.color.accent'),
            onTap: () => {
              this.pathStack.pushPathByName('settings', '');
            }
          })
          Divider().color($r('app.color.divider')).margin({ left: 46 })
          DocumentRow({
            icon: $r('sys.symbol.questionmark_circle'),
            title: $r('app.string.profile_service_help'),
            tint: $r('app.color.warning'),
            onTap: () => {
              this.pathStack.pushPathByName('help', '');
            }
          })
          Divider().color($r('app.color.divider')).margin({ left: 46 })
          DocumentRow({
            icon: $r('sys.symbol.envelope'),
            title: $r('app.string.profile_service_feedback'),
            tint: $r('app.color.success'),
            onTap: () => {
              this.pathStack.pushPathByName('feedback', '');
            }
          })
          Divider().color($r('app.color.divider')).margin({ left: 46 })
          DocumentRow({
            icon: $r('sys.symbol.info_circle'),
            title: $r('app.string.profile_service_about'),
            onTap: () => {
              this.pathStack.pushPathByName('about', '');
            }
          })
        }

        if (this.loggedIn()) {
          CraneCard() {
            DocumentRow({
              icon: $r('sys.symbol.lock_open'),
              title: $r('app.string.profile_sign_out'),
              tint: $r('app.color.warning'),
              showChevron: false,
              onTap: () => {
                this.signOut();
              }
            })
          }
        }

        Column({ space: 4 }) {
          Text(`${AppConfig.appName} ${AppConfig.versionName}`)
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
          Text($r('app.string.about_copyright'))
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
        }
        .width('100%')
        .alignItems(HorizontalAlign.Center)
        .margin({ top: 4 })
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
