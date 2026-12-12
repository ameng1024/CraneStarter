import { common, Want } from '@kit.AbilityKit';
import { AppContainer, AuthRepository, AuthSession } from 'common';
import { WebLinks } from '../core/WebLinks';
import { CraneCard, PrimaryButton, QuietButton } from '../components/Common';
import { AuthAgreementRow } from '../components/AuthAgreement';

/**
 * 登录页：账密走 /api/v1/auth/login，手机号验证码走 /auth/phone/code + /auth/phone/login。
 * 手机端固定 audience=web，普通用户也能登录（后台的系统账号校验不适用）。
 */
@ComponentV2
export struct LoginPage {
  @Param pathStack: NavPathStack = new NavPathStack();

  @Local mode: number = 0; // 0 账密，1 手机号验证码
  @Local account: string = '';
  @Local password: string = '';
  @Local phone: string = '';
  @Local code: string = '';
  @Local cooldown: number = 0;
  @Local sending: boolean = false;
  @Local submitting: boolean = false;
  @Local errorText: string = '';
  @Local debugFilled: boolean = false;
  @Local agreed: boolean = false;

  private container: AppContainer = AppContainer.get();
  private timerId: number = -1;

  aboutToDisappear(): void {
    this.stopCooldown();
  }

  /** 注册、找回密码都在官网完成，这里只负责把浏览器叫起来。 */
  private openUrl(uri: string): void {
    const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
    const want: Want = {
      action: 'ohos.want.action.viewData',
      uri: uri
    };
    context.startAbility(want).catch(() => {
      this.getUIContext().getPromptAction().showToast({
        message: $r('app.string.about_link_failed'),
        duration: 2000
      });
    });
  }

  private loggedIn(): boolean {
    return this.container.session.token !== undefined;
  }

  private stopCooldown(): void {
    if (this.timerId !== -1) {
      clearInterval(this.timerId);
      this.timerId = -1;
    }
  }

  private startCooldown(seconds: number): void {
    this.stopCooldown();
    this.cooldown = seconds;
    this.timerId = setInterval(() => {
      if (this.cooldown <= 1) {
        this.cooldown = 0;
        this.stopCooldown();
        return;
      }
      this.cooldown = this.cooldown - 1;
    }, 1000);
  }

  private async sendCode(): Promise<void> {
    const issue = AuthRepository.phoneIssue(this.phone);
    if (issue.length > 0) {
      this.errorText = issue;
      return;
    }
    this.errorText = '';
    this.sending = true;
    try {
      const ticket = await this.container.auth.sendPhoneCode(this.phone);
      const debugCode = ticket.debug_code ?? '';
      if (debugCode.length > 0) {
        this.code = debugCode;
        this.debugFilled = true;
      }
      this.startCooldown(ticket.cooldown ?? 60);
    } catch (error) {
      this.errorText = (error as Error).message;
    }
    this.sending = false;
  }

  private showAgreementDialog(): void {
    this.getUIContext().showAlertDialog({
      title: $r('app.string.auth_agree_dialog_title'),
      message: $r('app.string.auth_agree_dialog_body'),
      primaryButton: {
        value: $r('app.string.auth_agree_dialog_confirm'),
        action: () => {
          this.agreed = true;
          void this.signIn();
        }
      },
      secondaryButton: {
        value: $r('app.string.common_cancel'),
        action: () => {
        }
      }
    });
  }

  private async signIn(): Promise<void> {
    if (this.submitting) {
      return;
    }
    if (!this.agreed) {
      this.showAgreementDialog();
      return;
    }
    if (this.mode === 0) {
      if (this.account.trim().length === 0) {
        this.errorText = '请填写账号或邮箱';
        return;
      }
      if (this.password.length < 6) {
        this.errorText = '密码至少 6 位';
        return;
      }
    } else {
      const issue = AuthRepository.phoneIssue(this.phone);
      if (issue.length > 0) {
        this.errorText = issue;
        return;
      }
      const codeIssue = AuthRepository.codeIssue(this.code);
      if (codeIssue.length > 0) {
        this.errorText = codeIssue;
        return;
      }
    }

    this.submitting = true;
    this.errorText = '';
    try {
      let session: AuthSession;
      if (this.mode === 0) {
        session = await this.container.auth.login(this.account, this.password);
      } else {
        session = await this.container.auth.loginByPhone(this.phone, this.code);
      }
      await this.container.session.saveToken(session.token, AuthRepository.displayName(session));
      // 登录后立刻补一次心跳，不等下一个 30s
      void this.container.presence.beat();
      this.pathStack.pop();
    } catch (error) {
      this.errorText = (error as Error).message;
    }
    this.submitting = false;
  }

  private signOut(): void {
    this.container.signOut().then(() => {
      this.pathStack.pop();
    });
  }

  @Builder
  modeTab(index: number, title: ResourceStr) {
    Text(title)
      .layoutWeight(1)
      .height(36)
      .textAlign(TextAlign.Center)
      .fontSize(14)
      .fontWeight(this.mode === index ? FontWeight.Medium : FontWeight.Normal)
      .fontColor(this.mode === index ? $r('app.color.on_accent') : $r('app.color.text_secondary'))
      .backgroundColor(this.mode === index ? $r('app.color.accent') : Color.Transparent)
      .borderRadius(10)
      .onClick(() => {
        if (this.mode !== index) {
          this.mode = index;
          this.errorText = '';
          this.code = '';
          this.debugFilled = false;
          this.stopCooldown();
          this.cooldown = 0;
        }
      })
  }

  @Builder
  codeRow(sceneTitle: ResourceStr) {
    Row({ space: 10 }) {
      TextInput({ text: this.code, placeholder: sceneTitle })
        .type(InputType.Number)
        .layoutWeight(1)
        .fontSize(15)
        .placeholderColor($r('app.color.text_tertiary'))
        .backgroundColor($r('app.color.surface_muted'))
        .borderRadius(12)
        .padding({ left: 14, right: 14 })
        .height(48)
        .maxLength(6)
        .onChange((value: string) => {
          this.code = value.replace(/[^0-9]/g, '');
        })

      Row() {
        if (this.cooldown > 0) {
          Text($r('app.string.auth_resend_code'))
            .fontSize(14)
            .fontColor($r('app.color.text_tertiary'))
          Text(` ${this.cooldown}s`)
            .fontSize(14)
            .fontColor($r('app.color.text_tertiary'))
        } else if (this.sending) {
          Text($r('app.string.auth_send_code_sending'))
            .fontSize(14)
            .fontColor($r('app.color.text_tertiary'))
        } else {
          Text($r('app.string.auth_send_code'))
            .fontSize(14)
            .fontColor($r('app.color.accent'))
        }
      }
      .width(104)
      .height(44)
      .justifyContent(FlexAlign.Center)
      .borderRadius(12)
      .border({
        width: 1,
        color: this.cooldown === 0 && !this.sending ? $r('app.color.accent') : $r('app.color.divider')
      })
        .onClick(() => {
          if (this.cooldown === 0 && !this.sending) {
            void this.sendCode();
          }
        })
    }
    .width('100%')
    .margin({ top: 8 })
  }

  build() {
    Scroll() {
      Column({ space: 20 }) {
        CraneCard() {
          if (this.loggedIn()) {
            Text(this.container.session.displayName ?? $r('app.string.auth_current_account'))
              .fontSize(18)
              .fontWeight(FontWeight.Medium)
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
            Row({ space: 4 }) {
              this.modeTab(0, $r('app.string.auth_login_tab_password'))
              this.modeTab(1, $r('app.string.auth_login_tab_phone'))
            }
            .width('100%')
            .padding(4)
            .backgroundColor($r('app.color.surface_muted'))
            .borderRadius(12)

            if (this.mode === 0) {
              Text($r('app.string.demo_login_account'))
                .fontSize(13)
                .fontColor($r('app.color.text_secondary'))
                .width('100%')
                .margin({ top: 16 })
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
            } else {
              Text($r('app.string.auth_phone_label'))
                .fontSize(13)
                .fontColor($r('app.color.text_secondary'))
                .width('100%')
                .margin({ top: 16 })
              TextInput({ text: this.phone, placeholder: $r('app.string.auth_phone_hint') })
                .type(InputType.PhoneNumber)
                .width('100%')
                .fontSize(15)
                .placeholderColor($r('app.color.text_tertiary'))
                .backgroundColor($r('app.color.surface_muted'))
                .borderRadius(12)
                .padding({ left: 14, right: 14 })
                .height(48)
                .margin({ top: 8 })
                .maxLength(11)
                .onChange((value: string) => {
                  this.phone = value.replace(/[^0-9]/g, '');
                })

              Text($r('app.string.auth_code_label'))
                .fontSize(13)
                .fontColor($r('app.color.text_secondary'))
                .width('100%')
                .margin({ top: 16 })
              this.codeRow($r('app.string.auth_code_hint'))

              if (this.debugFilled) {
                Text($r('app.string.auth_debug_code_filled'))
                  .fontSize(12)
                  .fontColor($r('app.color.secondary'))
                  .width('100%')
                  .margin({ top: 8 })
              }
            }

            if (this.errorText.length > 0) {
              Text(this.errorText)
                .fontSize(12)
                .fontColor($r('app.color.danger'))
                .width('100%')
                .margin({ top: 12 })
            }

            AuthAgreementRow({
              agreed: this.agreed,
              onToggle: (value: boolean) => {
                this.agreed = value;
              }
            })
              .margin({ top: 16 })

            Column() {
              PrimaryButton({
                title: this.mode === 0 ? $r('app.string.demo_login_action') : $r('app.string.auth_login_tab_phone'),
                isEnabled: !this.submitting,
                onTap: () => {
                  void this.signIn();
                }
              })
            }
            .width('100%')
            .margin({ top: 12 })
          }
        }

        if (!this.loggedIn()) {
          Row() {
            Text($r('app.string.auth_forgot'))
              .fontSize(14)
              .fontColor($r('app.color.accent'))
              .onClick(() => {
                this.openUrl(WebLinks.forgotPasswordUrl);
              })
            Blank()
            Text($r('app.string.auth_register_link'))
              .fontSize(14)
              .fontColor($r('app.color.accent'))
              .onClick(() => {
                this.openUrl(WebLinks.registerUrl);
              })
          }
          .width('100%')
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
