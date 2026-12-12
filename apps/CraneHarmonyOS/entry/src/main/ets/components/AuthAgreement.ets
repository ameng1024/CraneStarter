import { common, Want } from '@kit.AbilityKit';
import { WebLinks } from '../core/WebLinks';

/**
 * 协议勾选行：方框 + 可点的《用户协议》《隐私政策》，登录、注册共用。
 * 默认不勾选，父页面按 `agreed` 拦住提交；协议点在浏览器里打开。
 */
@ComponentV2
export struct AuthAgreementRow {
  @Param agreed: boolean = false;
  @Event onToggle: (value: boolean) => void = () => {
  };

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

  build() {
    Row({ space: 6 }) {
      Checkbox({ name: 'auth-agreement' })
        .select(this.agreed)
        .width(20)
        .height(20)
        .selectedColor($r('app.color.accent'))
        .onChange((value: boolean) => {
          this.onToggle(value);
        })

      Flex({ wrap: FlexWrap.Wrap, alignItems: ItemAlign.Center, justifyContent: FlexAlign.Start }) {
        Text($r('app.string.auth_agreement_prefix'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
        Text($r('app.string.auth_agreement_terms'))
          .fontSize(12)
          .fontColor($r('app.color.accent'))
          .onClick(() => {
            this.openUrl(WebLinks.legalUrl('user-agreement'));
          })
        Text($r('app.string.auth_agreement_and'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
        Text($r('app.string.auth_agreement_privacy'))
          .fontSize(12)
          .fontColor($r('app.color.accent'))
          .onClick(() => {
            this.openUrl(WebLinks.legalUrl('privacy-policy'));
          })
      }
      .layoutWeight(1)
    }
    .width('100%')
    .alignItems(VerticalAlign.Center)
  }
}
