import { AppContainer } from 'common';
import { CraneCard, PrimaryButton, QuietButton } from '../components/Common';

interface LoginPayload {
  type: string;
  audience: string;
  username: string;
  password: string;
}

interface LoginResult {
  token: string;
}

/**
 * 登录页：账密直接走 /api/v1/auth/login，成功后把 Token 写进 SessionStore。
 * 手机端固定 audience=web，普通用户也能登录（后台的系统账号校验不适用）。
 */
@ComponentV2
export struct LoginPage {
  @Param pathStack: NavPathStack = new NavPathStack();

  @Local account: string = '';
  @Local password: string = '';
  private container: AppContainer = AppContainer.get();

  private loggedIn(): boolean {
    return this.container.session.token !== undefined;
  }

  private async signIn(): Promise<void> {
    const payload: LoginPayload = {
      type: 'account',
      audience: 'web',
      username: this.account.trim(),
      password: this.password
    };
    try {
      const result = await this.container.api.post<LoginResult>('/api/v1/auth/login', payload);
      await this.container.session.saveToken(result.token);
      // 登录后立刻补一次心跳，不等下一个 30s
      void this.container.presence.beat();
      this.pathStack.pop();
    } catch (error) {
      this.getUIContext().getPromptAction().showToast({
        message: (error as Error).message,
        duration: 2000
      });
    }
  }

  private signOut(): void {
    this.container.signOut().then(() => {
      this.pathStack.pop();
    });
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        CraneCard() {
          if (this.loggedIn()) {
            Text($r('app.string.demo_login_signed_in'))
              .fontSize(16)
              .fontColor($r('app.color.text_primary'))
              .width('100%')
            Text($r('app.string.login_signed_in_hint'))
              .fontSize(12)
              .fontColor($r('app.color.text_tertiary'))
              .width('100%')
              .margin({ top: 6 })
            Column() {
              QuietButton({
                title: $r('app.string.demo_login_logout'),
                destructive: true,
                onTap: () => {
                  this.signOut();
                }
              })
            }
            .width('100%')
            .margin({ top: 14 })
          } else {
            Text($r('app.string.demo_login_account'))
              .fontSize(13)
              .fontColor($r('app.color.text_secondary'))
              .width('100%')

            TextInput({ text: this.account, placeholder: $r('app.string.login_account_hint') })
              .width('100%')
              .fontSize(15)
              .placeholderColor($r('app.color.text_tertiary'))
              .backgroundColor($r('app.color.surface_muted'))
              .borderRadius(12)
              .padding({ left: 14, right: 14 })
              .height(48)
              .margin({ top: 8 })
              .onChange((value: string) => {
                this.account = value;
              })

            Text($r('app.string.demo_login_password'))
              .fontSize(13)
              .fontColor($r('app.color.text_secondary'))
              .width('100%')
              .margin({ top: 16 })

            TextInput({ text: this.password, placeholder: $r('app.string.login_password_hint') })
              .type(InputType.Password)
              .width('100%')
              .fontSize(15)
              .placeholderColor($r('app.color.text_tertiary'))
              .backgroundColor($r('app.color.surface_muted'))
              .borderRadius(12)
              .padding({ left: 14, right: 14 })
              .height(48)
              .margin({ top: 8 })
              .onChange((value: string) => {
                this.password = value;
              })

            Column() {
              PrimaryButton({
                title: $r('app.string.demo_login_action'),
                isEnabled: this.account.trim().length > 0 && this.password.length >= 6,
                onTap: () => {
                  void this.signIn();
                }
              })
            }
            .width('100%')
            .margin({ top: 20 })

            Text($r('app.string.login_agreement'))
              .fontSize(12)
              .fontColor($r('app.color.text_tertiary'))
              .width('100%')
              .lineHeight(18)
              .margin({ top: 12 })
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

/** 需要登录才能进入的示例页，由能力页的判断负责放行。 */
@ComponentV2
export struct MemberPage {
  @Param pathStack: NavPathStack = new NavPathStack();
  private container: AppContainer = AppContainer.get();

  build() {
    Scroll() {
      Column({ space: 14 }) {
        if (this.container.session.token !== undefined) {
          CraneCard() {
            Text($r('app.string.demo_member_body'))
              .fontSize(16)
              .fontColor($r('app.color.text_primary'))
              .width('100%')
            Column() {
              QuietButton({
                title: $r('app.string.demo_login_logout'),
                destructive: true,
                onTap: () => {
                  this.container.signOut().then(() => {
                    this.pathStack.pop();
                  });
                }
              })
            }
            .width('100%')
            .margin({ top: 14 })
          }
        } else {
          CraneCard() {
            PrimaryButton({
              title: $r('app.string.demo_login_action'),
              onTap: () => {
                this.pathStack.replacePathByName('login', '');
              }
            })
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
