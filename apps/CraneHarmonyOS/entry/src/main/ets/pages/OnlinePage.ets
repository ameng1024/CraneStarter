import { common, ConfigurationConstant } from '@kit.AbilityKit';
import { webview } from '@kit.ArkWeb';
import { LegalDoc, WebLinks } from '../core/WebLinks';

@ComponentV2
export struct OnlinePage {
  @Require @Param document: LegalDoc;
  @Local private failed: boolean = false;
  private controller: webview.WebviewController = new webview.WebviewController();

  private address(): string {
    if (this.document.slug === 'huawei-auth') {
      const dark = (this.getUIContext().getHostContext() as common.UIAbilityContext).config.colorMode === ConfigurationConstant.ColorMode.COLOR_MODE_DARK;
      return 'https://privacy.consumer.huawei.com/legal/id/authentication-terms.htm?code=CN&language=zh-CN' +
        (dark ? '&bgmode=black' : '');
    }
    return WebLinks.legalUrl(this.document.slug);
  }

  build() {
    Stack() {
      Web({ src: this.address(), controller: this.controller })
        .width('100%')
        .height('100%')
        .javaScriptAccess(this.document.slug === 'huawei-auth')
        .fileAccess(false)
        .onLoadIntercept((event: OnLoadInterceptEvent) => {
          const url = event.data.getRequestUrl();
          if (!event.data.isMainFrame()) {
            return false;
          }
          return url.split('#')[0] !== this.address();
        })
        .onErrorReceive((event: OnErrorReceiveEvent) => {
          if (event.request.isMainFrame()) {
            this.failed = true;
          }
        })
        .onHttpErrorReceive((event: OnHttpErrorReceiveEvent) => {
          if (event.request.isMainFrame()) {
            this.failed = true;
          }
        })
      if (this.failed) {
        Column({ space: 16 }) {
          Text($r('app.string.about_link_failed')).fontColor($r('app.color.text_secondary'))
          Button($r('app.string.retry')).onClick(() => {
            this.failed = false;
            this.controller.loadUrl(this.address());
          })
        }
        .justifyContent(FlexAlign.Center)
        .width('100%')
        .height('100%')
        .backgroundColor($r('app.color.background'))
      }
    }
    .width('100%')
    .height('100%')
  }
}
