import { accentColor } from '../core/Accent';
import { Account, Profile } from '../core/Account';
import { AppConfig, AppContainer } from 'common';
import { CraneCard, DocumentRow, SectionHeader, StatusPill } from '../components/Common';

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

  @Local profile?: Profile;
  @Local unread: number = 0;
  @Local failed: boolean = false;
  private generation: number = 0;

  private refresh(): void {
    const request = ++this.generation;
    const token = this.container.session.token;
    this.profile = undefined;
    this.unread = 0;
    this.failed = false;
    if (!token) {
      return;
    }
    const current = (): boolean => request === this.generation && token === this.container.session.token;
    this.container.api.get<Profile>('/api/v1/account/profile').then((data: Profile) => {
      if (current()) {
        this.profile = data;
      }
    }).catch(() => {
      if (current()) {
        this.failed = true;
      }
    });
    Account.inbox(1, 1).then(data => {
      if (current()) {
        this.unread = data.unread;
      }
    }).catch(() => {
      if (current()) {
        this.failed = true;
      }
    });
  }

  private signOut(): void {
    const token = this.container.session.token;
    this.getUIContext().getPromptAction().showDialog({
      message: $r('app.string.me_logout'),
      buttons: [
        { text: $r('app.string.common_cancel'), color: $r('app.color.text_secondary') },
        { text: $r('app.string.profile_sign_out'), color: $r('app.color.danger') }
      ]
    }).then(result => {
      if (result.index === 1 && token === this.container.session.token) {
        void this.container.signOut();
      }
    }).catch(() => {});
  }

  @Builder
  accountCard() {
    CraneCard() {
      Row({ space: 15 }) {
        Image($r('app.media.brand_mark'))
          .width(56)
          .height(56)
          .borderRadius(28)
          .opacity(this.loggedIn() ? 1 : 0.92)

        Column({ space: 5 }) {
          Row({ space: 8 }) {
            Text(this.loggedIn() ? (this.profile?.nickname || this.container.session.displayName || this.profile?.username || $r('app.string.profile_name_signed_in')) : $r('app.string.profile_name_guest'))
              .fontSize(18)
              .fontWeight(FontWeight.Medium)
              .fontColor($r('app.color.text_primary'))
              .flexShrink(1)
              .maxLines(1)
              .textOverflow({ overflow: TextOverflow.Ellipsis })
            if (this.loggedIn()) {
              StatusPill({ text: this.profile?.role === 'admin' ? $r('app.string.me_admin') : $r('app.string.me_user'), tint: $r('app.color.success') })
            }
          }
          .alignItems(VerticalAlign.Center)

          Text(this.loggedIn() ? (this.profile?.email || $r('app.string.profile_hint_signed_in')) : $r('app.string.profile_hint_guest'))
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
        }
        .alignItems(HorizontalAlign.Start)
        .layoutWeight(1)

        SymbolGlyph($r('sys.symbol.chevron_right'))
            .fontSize(16)
            .fontColor([$r('app.color.text_tertiary')])
      }
      .width('100%')
      .alignItems(VerticalAlign.Center)
      .onClick(() => {
        this.pathStack.pushPathByName(this.loggedIn() ? 'profileEdit' : 'login', '');
      })
    }
  }

  build() {
    Scroll() {
      Column({ space: 16 }) {
        Row() {
          Text($r('app.string.profile_title'))
            .fontSize(30)
            .fontWeight(FontWeight.Bold)
            .fontColor($r('app.color.text_primary'))
            .layoutWeight(1)
          Stack({ alignContent: Alignment.TopEnd }) {
            Button({ type: ButtonType.Circle, buttonStyle: ButtonStyleMode.NORMAL }) {
              SymbolGlyph($r('sys.symbol.bell')).fontSize(23).fontColor([$r('app.color.text_primary')])
            }
            .width(44).height(44)
            .backgroundColor($r('app.color.surface_muted'))
            .accessibilityText($r('app.string.me_messages'))
            .onClick(() => this.pathStack.pushPathByName(this.loggedIn() ? 'messages' : 'login', ''))
            if (this.loggedIn() && this.unread > 0) {
              Text(this.unread > 99 ? '99+' : this.unread.toString())
                .fontColor(Color.White).fontSize(11).padding({ left: 5, right: 5 })
                .height(17).borderRadius(9).backgroundColor($r('app.color.danger'))
                .hitTestBehavior(HitTestMode.None)
            }
          }
        }.width('100%').margin({ top: 8 })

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
        if (this.loggedIn() && this.failed) {
          Button($r('app.string.retry'), { buttonStyle: ButtonStyleMode.TEXTUAL })
            .onClick(() => this.refresh())
        }
        SectionHeader({ title: $r('app.string.me_service') })

        CraneCard() {
          DocumentRow({
            icon: $r('sys.symbol.gearshape'),
            title: $r('app.string.profile_service_settings'),
            tint: accentColor(),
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
    .onVisibleAreaChange([0], (visible: boolean) => {
      if (visible) {
        this.refresh();
      }
    })
  }
}
