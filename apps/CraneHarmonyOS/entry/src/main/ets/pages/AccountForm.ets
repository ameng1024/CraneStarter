import { accentColor } from '../core/Accent';
import { AppContainer, AuthRepository, AuthSession, CodeTicket } from 'common';
import { http } from '@kit.NetworkKit';
import { AuthAgreementRow } from '../components/AuthAgreement';

interface SocialBind {
  phone: string;
  code: string;
  ticket: string;
  agree: boolean;
}

interface Registration {
  phone: string;
  code: string;
  nickname?: string;
  agree: boolean;
}

interface Ticket extends CodeTicket {
  code?: string;
}

@ComponentV2
export struct AccountForm {
  @Require @Param pathStack: NavPathStack;
  @Require @Param action: string;
  @Param bindTicket: string = '';
  @Param username: string = '';
  @Local identity: string = '';
  @Local code: string = '';
  @Local nickname: string = '';
  @Local current: string = '';
  @Local password: string = '';
  @Local confirm: string = '';
  @Local agreed: boolean = false;
  @Local busy: boolean = false;
  @Local cooldown: number = 0;
  @Local error: string = '';
  private timer: number = -1;
  private app: AppContainer = AppContainer.get();
  private active: boolean = true;

  aboutToDisappear(): void {
    this.active = false;
    clearInterval(this.timer);
  }

  private byEmail(): boolean {
    return this.action === 'email' || (this.action === 'reset' && this.identity.includes('@'));
  }

  private validAddress(): boolean {
    return this.byEmail() ? /^[^\s@]+@[^\s@]+\.[^\s@]+$/.test(this.identity.trim()) :
      AuthRepository.phoneIssue(this.identity).length === 0;
  }

  private needsCode(): boolean {
    return this.action !== 'password' && this.action !== 'delete';
  }

  private consentRequired(): boolean {
    return this.action === 'register' || this.action === 'socialBind';
  }

  private canSend(): boolean {
    return !this.busy && !this.cooldown && this.validAddress() && (!this.consentRequired() || this.agreed);
  }

  private valid(): boolean {
    if (this.needsCode() && (!this.validAddress() || AuthRepository.codeIssue(this.code))) {
      return false;
    }
    if (this.action === 'delete') {
      return !!this.username && this.identity.trim() === this.username && !!this.current;
    }
    if (this.action === 'reset' || this.action === 'password') {
      return (this.action === 'reset' || !!this.current) && !AuthRepository.passwordIssue(this.password) &&
        this.password === this.confirm;
    }
    return !this.consentRequired() || this.agreed;
  }

  private async send(): Promise<void> {
    if (!this.canSend()) {
      return;
    }
    this.busy = true;
    this.error = '';
    const email = this.byEmail();
    const bind = this.action === 'phone' || this.action === 'email';
    const path = this.action === 'socialBind' ? '/auth/oauth/phone/code' : bind ? '/account/bindings/' + this.action + '/code' :
      (email ? '/auth/password/code' : '/auth/phone/code');
    const body: Record<string, string> = {};
    body[email ? 'email' : 'phone'] = this.identity.trim();
    if (this.action === 'socialBind') {
      body['ticket'] = this.bindTicket;
    } else if (!bind && !email) {
      body['scene'] = this.action;
    }
    try {
      const ticket = await this.app.api.post<Ticket>('/api/v1' + path, body);
      if (!this.active) {
        return;
      }
      this.code = ticket.debug_code || ticket.code || '';
      const deadline = Date.now() + (ticket.cooldown || 60) * 1000;
      this.cooldown = ticket.cooldown || 60;
      this.timer = setInterval(() => {
        this.cooldown = Math.max(0, Math.ceil((deadline - Date.now()) / 1000));
        if (!this.cooldown) {
          clearInterval(this.timer);
        }
      }, 1000);
    } catch (err) {
      this.error = (err as Error).message;
    } finally {
      this.busy = false;
    }
  }

  private async submit(): Promise<void> {
    if (this.busy || !this.valid()) {
      return;
    }
    this.busy = true;
    this.error = '';
    const token = this.app.session.token;
    const value = this.identity.trim();
    const body: Record<string, string> = {};
    try {
      if (this.action === 'socialBind') {
        const payload: SocialBind = { ticket: this.bindTicket, phone: value, code: this.code, agree: this.agreed };
        const user = await this.app.api.post<AuthSession>('/api/v1/auth/oauth/bind', payload);
        if (!this.active || this.app.session.token !== token) {
          return;
        }
        if (!user.token) {
          this.getUIContext().getPromptAction().showToast({ message: $r('app.string.oauth_failed') });
          return;
        }
        await this.app.session.saveToken(user.token, AuthRepository.displayName(user));
        void this.app.presence.beat();
      } else if (this.action === 'register') {
        const registration: Registration = {
          phone: value, code: this.code, nickname: this.nickname.trim() || undefined, agree: this.agreed
        };
        const session = await this.app.api.post<AuthSession>('/api/v1/auth/phone/register', registration);
        if (!this.active || token !== this.app.session.token) {
          return;
        }
        await this.app.session.saveToken(session.token, AuthRepository.displayName(session));
        void this.app.presence.beat();
      } else if (this.action === 'reset') {
        body[this.byEmail() ? 'email' : 'phone'] = value;
        body['code'] = this.code;
        body['password'] = this.password;
        await this.app.api.acknowledge(this.byEmail() ? '/api/v1/auth/password/reset' :
          '/api/v1/auth/phone/password/reset', body);
      } else if (!token) {
        return;
      } else if (this.action === 'password') {
        body['old_password'] = this.current;
        body['new_password'] = this.password;
        await this.app.api.acknowledge('/api/v1/account/password', body, http.RequestMethod.PUT);
      } else if (this.action === 'delete') {
        body['confirm_name'] = value;
        body['password'] = this.current;
        await this.app.api.acknowledge('/api/v1/account/delete', body);
      } else {
        body[this.action] = value;
        body['code'] = this.code;
        if (this.action === 'phone') {
          body['provider'] = 'phone';
        }
        await this.app.api.acknowledge('/api/v1/account/bindings' + (this.byEmail() ? '/email' : ''), body);
      }
      const exit = this.action === 'password' || this.action === 'delete';
      if (exit && token === this.app.session.token) {
        await this.app.session.clear();
      }
      if (!this.active) {
        return;
      }
      this.getUIContext().getPromptAction().showToast({
        message: this.action === 'reset' ? $r('app.string.auth_reset_success') : $r('app.string.me_done')
      });
      if (exit || this.consentRequired()) {
        this.pathStack.clear();
      } else {
        this.pathStack.pop();
      }
    } catch (err) {
      this.error = (err as Error).message;
    } finally {
      this.busy = false;
    }
  }

  private requestSubmit(): void {
    if (this.action !== 'delete') {
      void this.submit();
      return;
    }
    this.getUIContext().getPromptAction().showDialog({
      title: $r('app.string.me_delete'), message: $r('app.string.me_danger'),
      buttons: [
        { text: $r('app.string.common_cancel'), color: $r('app.color.text_secondary') },
        { text: $r('app.string.me_delete'), color: $r('app.color.danger') }
      ]
    }).then(result => {
      if (result.index === 1) {
        void this.submit();
      }
    }).catch(() => {});
  }

  build() {
    Scroll() {
      Column({ space: 16 }) {
        if (this.action === 'delete') {
          Text($r('app.string.me_danger')).fontColor($r('app.color.danger'))
          Text(this.username).fontWeight(FontWeight.Medium)
          TextInput({ text: this.identity, placeholder: $r('app.string.me_username') })
            .onChange((value: string) => { this.identity = value; })
        }
        if (this.needsCode()) {
          TextInput({ text: this.identity, placeholder: this.action === 'reset' ? $r('app.string.login_account_hint') :
            (this.action === 'email' ? $r('app.string.auth_email_hint') : $r('app.string.auth_phone_hint')) })
            .type(this.action === 'email' ? InputType.Email :
              (this.action === 'reset' ? InputType.Normal : InputType.Number))
            .onChange((value: string) => {
              this.identity = value;
              this.code = '';
              this.error = '';
            })
          Row({ space: 8 }) {
            TextInput({ text: this.code, placeholder: $r('app.string.auth_code_hint') })
              .type(InputType.Number).maxLength(6).layoutWeight(1)
              .onChange((value: string) => { this.code = value; })
            Button(this.cooldown ? this.cooldown + 's' : $r('app.string.auth_send_code'),
              { buttonStyle: ButtonStyleMode.NORMAL })
              .enabled(this.canSend()).fontSize(14).onClick(() => { void this.send(); })
          }
        }
        if (this.action === 'register') {
          TextInput({ text: this.nickname, placeholder: $r('app.string.auth_nickname_optional') })
            .maxLength(24).onChange((value: string) => { this.nickname = value; })
        }
        if (this.action === 'socialBind') {
          Text($r('app.string.oauth_phone')).fontSize(14).fontColor($r('app.color.text_secondary'))
        }
        if (this.consentRequired()) {
          AuthAgreementRow({ pathStack: this.pathStack, agreed: this.agreed,
            onToggle: (value: boolean) => { this.agreed = value; } })
        }
        if (this.action === 'password' || this.action === 'delete') {
          TextInput({ text: this.current, placeholder: $r('app.string.me_current') })
            .type(InputType.Password).onChange((value: string) => { this.current = value; })
        }
        if (this.action === 'reset' || this.action === 'password') {
          Text($r('app.string.auth_new_password')).width('100%')
          TextInput({ text: this.password, placeholder: $r('app.string.auth_password_hint') })
            .type(InputType.Password).onChange((value: string) => { this.password = value; })
          TextInput({ text: this.confirm, placeholder: $r('app.string.auth_confirm_new_password') })
            .type(InputType.Password).onChange((value: string) => { this.confirm = value; })
          if (this.confirm && this.confirm !== this.password) {
            Text($r('app.string.me_mismatch')).fontColor($r('app.color.danger'))
          }
        }
        if (this.error) {
          Text(this.error).fontColor($r('app.color.danger'))
        }
        Button(this.action === 'register' ? $r('app.string.auth_register_action') :
          (this.action === 'delete' ? $r('app.string.me_delete') : $r('app.string.common_confirm')))
          .width('100%').enabled(this.valid() && !this.busy)
          .backgroundColor(this.action === 'delete' ? $r('app.color.danger') : accentColor())
          .onClick(() => this.requestSubmit())
        if (this.busy) {
          LoadingProgress().width(32)
        }
      }.padding(20).width('100%').enabled(!this.busy)
    }.height('100%').width('100%').align(Alignment.Top)
  }
}
