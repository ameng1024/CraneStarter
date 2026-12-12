import { authentication, loginComponentManager, LoginWithHuaweiIDButton } from '@kit.AccountKit';
import { common } from '@kit.AbilityKit';
import { SocialLogin, SocialRequest, SocialResult } from '../core/SocialLogin';
import { accentColor } from '../core/Accent';
import { AppConfig, AppContainer, AuthRepository } from 'common';
import { CraneCard, PrimaryButton, QuietButton } from '../components/Common';
import { AuthAgreementRow } from '../components/AuthAgreement';

/**
 * 华为账号、短信及第三方登录。密码登录由独立页面处理。
 * 手机端固定 audience=web，普通用户也能登录（后台的系统账号校验不适用）。
 */
@ComponentV2
export struct LoginPage {
  @Param pathStack: NavPathStack = new NavPathStack();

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

  @Local waiting: boolean = false;
  private active: boolean = true;
  private huawei: loginComponentManager.LoginWithHuaweiIDButtonController =
    new loginComponentManager.LoginWithHuaweiIDButtonController();
  @Local private alternatives: boolean = false;
  @Local private preparing: boolean = SocialLogin.huaweiConfigured;
  @Local private maskedPhone: string = '';
  private quickParams: loginComponentManager.LoginWithHuaweiIDButtonParams = {
    style: loginComponentManager.Style.BUTTON_RED, borderRadius: 24, loginType: loginComponentManager.LoginType.QUICK_LOGIN
  };
  private huaweiParams: loginComponentManager.LoginWithHuaweiIDButtonParams = {
    style: loginComponentManager.Style.BUTTON_RED, borderRadius: 24, textAndIconStyle: true, loginType: loginComponentManager.LoginType.ID
  };

  private async prepareHuawei(): Promise<void> {
    const timeout = setTimeout(() => { this.preparing = false; }, 2500);
    try {
      const request = new authentication.HuaweiIDProvider().createAuthorizationWithHuaweiIDRequest();
      request.scopes = ['quickLoginAnonymousPhone'];
      request.forceAuthorization = false;
      const controller = new authentication.AuthenticationController(this.getUIContext().getHostContext());
      const response = await controller.executeRequest(request) as authentication.AuthorizationWithHuaweiIDResponse;
      const masked = response.data?.extraInfo?.['quickLoginAnonymousPhone'];
      if (this.active && this.preparing && !this.alternatives && typeof masked === 'string' && masked.includes('*')) {
        this.maskedPhone = masked;
      }
    } catch {
      // 未授权、无绑定号码或无网络时保留普通华为账号登录。
    } finally {
      clearTimeout(timeout);
      this.preparing = false;
    }
  }

  private switchLogin(other: boolean): void {
    if (this.waiting || this.submitting || this.sending) {
      return;
    }
    this.alternatives = other;
    this.agreed = false;
    this.errorText = '';
    this.code = '';
    this.debugFilled = false;
    if (other) {
      this.preparing = false;
      this.maskedPhone = '';
    } else if (SocialLogin.huaweiConfigured) {
      this.preparing = true;
      void this.prepareHuawei();
    }
  }

  aboutToAppear(): void {
    if (SocialLogin.huaweiConfigured) {
      void this.prepareHuawei();
    }
    this.huawei.onClickLoginWithHuaweiIDButton((error, credential) => {
      if (!this.active || this.alternatives || !this.ready()) {
        return;
      }
      if (error || !credential?.authorizationCode) {
        this.notice($r('app.string.oauth_failed'));
        return;
      }
      this.exchange({ provider: 'huawei', code: credential.authorizationCode });
    });
    this.updateConsent();
  }

  @Monitor('agreed', 'waiting', 'submitting', 'sending')
  updateConsent(): void {
    this.huawei.setAgreementStatus(this.agreed ? loginComponentManager.AgreementStatus.ACCEPTED :
      loginComponentManager.AgreementStatus.NOT_ACCEPTED);
    this.huawei.setEnabled(this.ready() && !this.alternatives && SocialLogin.huaweiConfigured);
  }

  private ready(): boolean {
    return this.agreed && !this.submitting && !this.sending && !this.waiting && !this.loggedIn();
  }

  private notice(message: Resource): void {
    this.getUIContext().getPromptAction().showToast({ message: message });
  }

  private authorize(provider: string): void {
    if (!this.ready()) {
      return;
    }
    this.errorText = '';
    this.waiting = true;
    const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
    SocialLogin.start(provider, context, (request?: SocialRequest, reason?: Resource) => {
      this.waiting = false;
      if (reason) {
        this.notice(reason);
      } else if (request && this.active && this.ready()) {
        void this.exchange(request);
      }
    });
  }

  private async exchange(request: SocialRequest): Promise<void> {
    if (!this.ready()) {
      return;
    }
    this.submitting = true;
    this.errorText = '';
    try {
      const result = await this.container.api.post<SocialResult>('/api/v1/auth/oauth/login', request);
      if (!this.active || this.loggedIn() || !this.agreed) {
        return;
      }
      if (result.bind_required && result.ticket) {
            this.code = '';
        this.pathStack.pushPathByName('socialBind', result.ticket);
      } else if (!result.bind_required && result.token) {
        await this.container.session.saveToken(result.token, AuthRepository.displayName(result));
        void this.container.presence.beat();
        this.pathStack.pop();
      } else {
        this.notice($r('app.string.oauth_failed'));
      }
    } catch (err) {
      this.errorText = (err as Error).message;
    } finally {
      this.submitting = false;
    }
  }

  @Builder
  providerButton(id: string, icon: Resource, title: Resource) {
    Column({ space: 6 }) {
      Stack() {
        Image(icon).width(28).height(28)
      }
      .width(44).height(44).borderRadius(22)
      .backgroundColor(id === 'wechat' ? '#1607C160' : '#1612B7F5')
      .border({ width: 1, color: id === 'wechat' ? '#5507C160' : '#5512B7F5' })
      Text(title).fontSize(13).fontColor($r('app.color.text_secondary'))
    }.layoutWeight(1).enabled(this.ready()).opacity(this.ready() ? 1 : 0.5).accessibilityGroup(true)
    .onClick(() => this.authorize(id))
  }

  @Builder
  socialOptions() {
    Column({ space: 18 }) {
      Row({ space: 14 }) {
        Divider().layoutWeight(1).color($r('app.color.divider'))
        Text($r('app.string.oauth_more')).fontSize(13).fontColor($r('app.color.text_secondary'))
        Divider().layoutWeight(1).color($r('app.color.divider'))
      }
      Row() {
        Column({ space: 6 }) {
          Stack() {
            SymbolGlyph($r('sys.symbol.lock')).fontSize(24).fontColor([accentColor()])
          }.width(44).height(44).backgroundColor($r('app.color.surface_muted')).borderRadius(22)
          Text($r('app.string.auth_login_tab_password')).fontSize(13).fontColor($r('app.color.text_secondary'))
        }.layoutWeight(1).accessibilityGroup(true).enabled(!this.sending && !this.submitting && !this.waiting)
        .onClick(() => this.pathStack.pushPathByName('passwordLogin', ''))
        this.providerButton('wechat', $r('app.media.ic_login_wechat'), $r('app.string.oauth_wechat'))
        this.providerButton('qq', $r('app.media.ic_login_qq'), $r('app.string.oauth_qq'))
      }.width('100%')
      if (this.waiting) {
        Button($r('app.string.oauth_wait'), { buttonStyle: ButtonStyleMode.TEXTUAL })
          .onClick(() => {
            SocialLogin.cancel();
            this.waiting = false;
          })
      }
    }.width('100%').margin({ top: 14 })
  }

  aboutToDisappear(): void {
    this.active = false;
    SocialLogin.cancel();
    this.stopCooldown();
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

  private canSendCode(): boolean {
    return !this.waiting && this.agreed && !this.sending && !this.submitting && this.cooldown === 0 &&
      AuthRepository.phoneIssue(this.phone).length === 0;
  }

  private canSubmit(): boolean {
    if (this.waiting || !this.agreed || this.sending || this.submitting) {
      return false;
    }
    return AuthRepository.phoneIssue(this.phone).length === 0 && AuthRepository.codeIssue(this.code).length === 0;
  }

  private async sendCode(): Promise<void> {
    if (!this.canSendCode()) {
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

  private async signIn(): Promise<void> {
    if (!this.canSubmit()) {
      return;
    }
    this.submitting = true;
    this.errorText = '';
    try {
      const session = await this.container.auth.loginByPhone(this.phone, this.code, this.agreed);
      if (!this.active || this.loggedIn()) {
        return;
      }
      this.agreed = false;
      this.code = '';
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
  codeRow(sceneTitle: ResourceStr) {
    Row({ space: 10 }) {
      TextInput({ text: this.code, placeholder: sceneTitle })
        .type(InputType.Number)
        .enabled(!this.sending && !this.submitting)
        .layoutWeight(1)
        .fontSize(15)
        .placeholderColor($r('app.color.text_tertiary'))
        .backgroundColor($r('app.color.surface_muted'))
        .borderRadius(12)
        .padding({ left: 14, right: 14 })
        .height(48)
        .maxLength(6)
        .onChange((value: string) => {
          this.debugFilled = false;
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
            .fontColor(accentColor())
        }
      }
      .enabled(this.canSendCode())
      .opacity(this.canSendCode() || this.sending || this.cooldown > 0 ? 1 : 0.45)
      .width(104)
      .height(44)
      .justifyContent(FlexAlign.Center)
      .borderRadius(12)
      .border({
        width: 1,
        color: this.cooldown === 0 && !this.sending ? accentColor() : $r('app.color.divider')
      })
      .onClick(() => {
        void this.sendCode();
      })
    }
    .width('100%')
    .margin({ top: 8 })
  }

  @Builder
  huaweiLanding() {
    Column({ space: 12 }) {
      Image($r('app.media.brand_mark')).width(84).height(84).borderRadius(22)
      Text(AppConfig.appName).fontSize(25).fontWeight(FontWeight.Bold).fontColor($r('app.color.text_primary'))
      Column({ space: 6 }) {
        if (this.preparing) {
          LoadingProgress().width(30).height(30)
        } else if (this.maskedPhone.length > 0) {
          Text(this.maskedPhone).fontSize(26).fontWeight(FontWeight.Medium)
          Text($r('app.string.hw_linked')).fontSize(14).fontColor($r('app.color.text_secondary'))
        }
      }.height(86).justifyContent(FlexAlign.Center)
      if (!this.preparing) {
        Column() {
          LoginWithHuaweiIDButton({
            params: this.maskedPhone.length > 0 ? this.quickParams : this.huaweiParams,
            controller: this.huawei
          })
            .width('100%').height(48)
            .enabled(this.ready() && SocialLogin.huaweiConfigured)
            .hitTestBehavior(SocialLogin.huaweiConfigured ? HitTestMode.Default : HitTestMode.None)
        }.width('100%').onClick(() => {
          if (!SocialLogin.huaweiConfigured && this.agreed) {
            this.notice($r('app.string.oauth_config'));
          }
        })
      } else {
        Blank().height(48)
      }
      Button($r('app.string.phone_login_title'), { buttonStyle: ButtonStyleMode.NORMAL })
        .width('100%').height(48).fontSize(16).fontColor($r('app.color.text_primary'))
        .backgroundColor($r('app.color.surface_muted')).enabled(!this.submitting && !this.waiting)
        .onClick(() => this.switchLogin(true))
      if (this.errorText.length > 0) {
        Text(this.errorText).fontSize(13).fontColor($r('app.color.danger'))
      }
      AuthAgreementRow({ pathStack: this.pathStack, quick: this.maskedPhone.length > 0,
        agreed: this.agreed, busy: this.submitting || this.preparing || this.waiting,
        onToggle: (value: boolean) => { this.agreed = value; }
      }).margin({ top: 10 })
      if (this.submitting) {
        LoadingProgress().width(30).height(30)
      }
      this.socialOptions()
    }.width('100%').constraintSize({ maxWidth: 420 }).padding({ top: 56, left: 8, right: 8 })
  }

  build() {
    NavDestination() {
      this.loginContent()
    }
    .title(this.alternatives ? $r('app.string.phone_login_title') : $r('app.string.demo_login_title'))
    .backgroundColor($r('app.color.background'))
  }

  @Builder
  loginContent() {
    Scroll() {
      Column({ space: 20 }) {
        if (!this.loggedIn() && !this.alternatives) {
          this.huaweiLanding()
        } else {
          if (this.loggedIn()) {
            CraneCard() {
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
            }
          } else {
            Column() {
              Text($r('app.string.auth_phone_label'))
                .fontSize(13)
                .fontColor($r('app.color.text_secondary'))
                .width('100%')
                .margin({ top: 16 })
              TextInput({ text: this.phone, placeholder: $r('app.string.auth_phone_hint') })
                .type(InputType.PhoneNumber)
                .enabled(!this.sending && !this.submitting)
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
                  const digits = value.replace(/[^0-9]/g, '');
                  if (this.phone !== digits) {
                    this.phone = digits;
                    this.code = '';
                    this.debugFilled = false;
                    this.errorText = '';
                  }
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
              if (this.errorText.length > 0) {
                Text(this.errorText)
                  .fontSize(12)
                  .fontColor($r('app.color.danger'))
                  .width('100%')
                  .margin({ top: 12 })
              }

              AuthAgreementRow({
                pathStack: this.pathStack,
                busy: this.waiting || this.submitting || this.sending,
                agreed: this.agreed,
                onToggle: (value: boolean) => {
                  this.agreed = value;
                }
              })
                .margin({ top: 16 })

              Column() {
                PrimaryButton({
                  title: $r('app.string.auth_login_tab_phone'),
                  isEnabled: this.canSubmit(),
                  onTap: () => {
                    void this.signIn();
                  }
                })
              }
              .width('100%')
              .margin({ top: 12 })
            }.width('100%')
          }
          if (this.alternatives && !this.loggedIn()) {
            Button($r('app.string.hw_back'), { buttonStyle: ButtonStyleMode.TEXTUAL })
              .fontColor(accentColor()).width('100%').onClick(() => this.switchLogin(false))
          }
        }
      }
      .width('100%')
      .padding({ left: 20, right: 20, top: 8, bottom: 24 })
      .alignItems(HorizontalAlign.Center)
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
