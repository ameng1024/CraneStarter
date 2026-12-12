import { AppContainer } from 'common';
import { Account, Overview, Profile } from '../core/Account';
import { CraneCard, DocumentRow, InfoRow, PrimaryButton } from '../components/Common';

@ComponentV2
export struct AccountPage {
  @Require @Param pathStack: NavPathStack;
  @Param security: boolean = false;
  @Local data?: Overview;
  @Local failed: boolean = false;
  @Local nickname: string = '';
  @Local saving: boolean = false;
  private app: AppContainer = AppContainer.get();

  private async load(): Promise<void> {
    const token = this.app.session.token;
    this.failed = false;
    try {
      const result = await Account.overview();
      if (this.app.session.token === token) {
        this.data = result;
        this.nickname = result.profile.nickname ?? '';
      }
    } catch {
      this.failed = true;
    }
  }

  private async save(): Promise<void> {
    const token = this.app.session.token;
    const name = this.nickname.trim();
    if (!token || this.saving || !name || Array.from(name).length > 50) {
      return;
    }
    this.saving = true;
    try {
      const body: Record<string, string> = { 'nickname': name };
      await this.app.api.put<Profile>('/api/v1/account/profile', body);
      if (this.app.session.token === token) {
        await this.app.session.rename(name);
        this.getUIContext().getPromptAction().showToast({ message: $r('app.string.me_saved') });
        this.pathStack.pop();
      }
    } catch (error) {
      this.getUIContext().getPromptAction().showToast({ message: (error as Error).message });
    } finally {
      this.saving = false;
    }
  }

  build() {
    Scroll() {
      Column({ space: 16 }) {
        if (!this.app.session.token) {
          if (this.security) {
            CraneCard() {
              SymbolGlyph($r('sys.symbol.lock')).fontSize(32).fontColor([$r('app.color.text_secondary')])
              Text($r('app.string.security_guest_hint'))
                .fontSize(15).fontColor($r('app.color.text_secondary')).textAlign(TextAlign.Center)
                .margin({ top: 12, bottom: 20 })
              PrimaryButton({
                title: $r('app.string.demo_login_action'),
                onTap: () => this.pathStack.pushPathByName('login', '')
              })
            }
          } else {
            Button($r('app.string.demo_login_action')).onClick(() => this.pathStack.replacePathByName('login', ''))
          }
        } else if (this.failed) {
          Text($r('app.string.me_failed'))
          Button($r('app.string.retry')).onClick(() => { void this.load(); })
        } else if (!this.data) {
          LoadingProgress().width(36)
        } else {
          CraneCard() {
            InfoRow({ label: $r('app.string.me_username'), value: this.data.profile.username })
            if (this.security) {
              InfoRow({ label: $r('app.string.me_nickname'), value: this.data.profile.nickname || '—' })
            }
            InfoRow({ label: $r('app.string.me_last'), value: this.data.security.last_login_at || this.data.profile.last_login_at || '—' })
          }
          if (!this.security) {
            Text($r('app.string.me_nickname')).width('100%')
            TextInput({ text: this.nickname, placeholder: $r('app.string.me_nickname') })
              .enabled(!this.saving).showCounter(true).maxLength(50)
              .onChange((value: string) => { this.nickname = value; })
            Button($r('app.string.me_save')).width('100%')
              .enabled(!this.saving && !!this.nickname.trim() && this.nickname.trim() !== this.data.profile.nickname)
              .onClick(() => { void this.save(); })
          }
          CraneCard() {
            DocumentRow({
              icon: $r('sys.symbol.phone'), title: $r('app.string.me_phone'),
              subtitle: this.data.security.phone || this.data.profile.phone || '',
              showChevron: !this.data.security.phone && !this.data.profile.phone,
              onTap: () => {
                if (!this.data?.security.phone && !this.data?.profile.phone) {
                  this.pathStack.pushPathByName('phone', '');
                }
              }
            })
            Divider().color($r('app.color.divider'))
            DocumentRow({
              icon: $r('sys.symbol.envelope'), title: $r('app.string.me_email'),
              subtitle: this.data.security.email || this.data.profile.email || '',
              showChevron: !this.data.security.email && !this.data.profile.email,
              onTap: () => {
                if (!this.data?.security.email && !this.data?.profile.email) {
                  this.pathStack.pushPathByName('email', '');
                }
              }
            })
            Divider().color($r('app.color.divider'))
            if (this.security) {
              DocumentRow({ icon: $r('sys.symbol.lock'), title: $r('app.string.me_password'),
                onTap: () => this.pathStack.pushPathByName('password', '') })
            } else {
              DocumentRow({ icon: $r('sys.symbol.lock'), title: $r('app.string.me_security'),
                onTap: () => this.pathStack.pushPathByName('security', '') })
            }
          }
          if (this.security) {
            Button($r('app.string.me_delete'), { buttonStyle: ButtonStyleMode.TEXTUAL })
              .fontColor($r('app.color.danger'))
              .onClick(() => this.pathStack.pushPathByName('delete', this.data?.profile.username))
          }
        }
      }.width('100%').padding(20)
    }.width('100%').height('100%').align(Alignment.Top)
    .onVisibleAreaChange([0], (visible: boolean) => {
      if (visible && this.app.session.token) {
        void this.load();
      }
    })
  }
}
