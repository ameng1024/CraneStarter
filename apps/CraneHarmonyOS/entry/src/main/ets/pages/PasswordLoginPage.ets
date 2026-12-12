import { AppContainer, AuthRepository } from 'common';
import { accentColor } from '../core/Accent';
import { AuthAgreementRow } from '../components/AuthAgreement';
import { PrimaryButton } from '../components/Common';

@ComponentV2
export struct PasswordLoginPage {
  @Require @Param pathStack: NavPathStack;
  @Local account: string = '';
  @Local password: string = '';
  @Local agreed: boolean = false;
  @Local submitting: boolean = false;
  @Local errorText: string = '';
  private active: boolean = true;

  aboutToDisappear(): void {
    this.active = false;
    this.password = '';
  }

  private canSubmit(): boolean {
    return this.agreed && !this.submitting && this.account.trim().length > 0 && this.password.length >= 6;
  }

  private async signIn(): Promise<void> {
    if (!this.canSubmit()) {
      return;
    }
    const app = AppContainer.get();
    this.submitting = true;
    this.errorText = '';
    try {
      const session = await app.auth.login(this.account, this.password);
      if (!this.active || app.session.token) {
        return;
      }
      await app.session.saveToken(session.token, AuthRepository.displayName(session));
      void app.presence.beat();
      if (this.active) {
        const previous = this.pathStack.size() - 3;
        if (previous < 0) {
          this.pathStack.clear();
        } else {
          this.pathStack.popToIndex(previous);
        }
      }
    } catch (err) {
      this.errorText = (err as Error).message;
    } finally {
      this.submitting = false;
    }
  }

  build() {
    Scroll() {
      Column() {
        Text($r('app.string.demo_login_account'))
          .fontSize(13)
          .fontColor($r('app.color.text_secondary'))
          .width('100%')
          .margin({ top: 16 })
        TextInput({ text: this.account, placeholder: $r('app.string.login_account_hint') })
          .enabled(!this.submitting)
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
          .enabled(!this.submitting)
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
        if (this.errorText.length > 0) {
          Text(this.errorText)
            .fontSize(12)
            .fontColor($r('app.color.danger'))
            .width('100%')
            .margin({ top: 12 })
        }

        AuthAgreementRow({
          pathStack: this.pathStack,
          busy: this.submitting,
          agreed: this.agreed,
          onToggle: (value: boolean) => {
            this.agreed = value;
          }
        })
          .margin({ top: 16 })

        Column() {
          PrimaryButton({
            title: $r('app.string.demo_login_action'),
            isEnabled: this.canSubmit(),
            onTap: () => {
              void this.signIn();
            }
          })
        }
        .width('100%')
        .margin({ top: 12 })
        Row() {
          Text($r('app.string.auth_forgot')).fontColor(accentColor()).fontSize(14)
            .onClick(() => this.pathStack.pushPathByName('reset', ''))
          Blank()
        }.width('100%').margin({ top: 20 }).enabled(!this.submitting)
      }.width('100%').padding({ left: 20, right: 20, top: 8, bottom: 24 })
    }.height('100%').width('100%').align(Alignment.Top).backgroundColor($r('app.color.background'))
  }
}
