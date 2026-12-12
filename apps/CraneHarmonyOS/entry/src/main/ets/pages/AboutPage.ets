import { common, Want } from '@kit.AbilityKit';
import { AppConfig } from 'common';
import { CraneCard, DocumentRow, SectionHeader } from '../components/Common';
import { LEGAL_DOCS, LegalDoc, WebLinks } from '../core/WebLinks';

/**
 * 关于我们：品牌信息、支持入口（好评 / 官网 / 邮件 / 反馈）与全部合规文件。
 * 合规正文托管在官网，在应用内阅读；页脚展示备案号与版权。
 */
@ComponentV2
export struct AboutPage {
  @Param pathStack: NavPathStack = new NavPathStack();

  private openUrl(uri: string): void {
    const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
    const want: Want = {
      action: 'ohos.want.action.viewData',
      uri: uri
    };
    context.startAbility(want).catch(() => {
      this.toast($r('app.string.about_link_failed'));
    });
  }

  private openStore(): void {
    const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
    const want: Want = {
      action: 'ohos.want.action.viewData',
      uri: WebLinks.storeDetail()
    };
    context.startAbility(want).catch(() => {
      this.toast($r('app.string.about_rate_unavailable'));
    });
  }

  private sendMail(): void {
    const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
    const subject = encodeURIComponent('CraneStarter 意见反馈');
    const body = encodeURIComponent(
      `描述你遇到的问题或建议：\n\n——\n应用版本：${AppConfig.versionName}\n平台：HarmonyOS`
    );
    const want: Want = {
      action: 'ohos.want.action.sendToData',
      uri: `mailto:${AppConfig.supportEmail}?subject=${subject}&body=${body}`
    };
    context.startAbility(want).catch(() => {
      this.toast($r('app.string.help_mail_unavailable'));
    });
  }

  private toast(message: Resource): void {
    this.getUIContext().getPromptAction().showToast({ message: message, duration: 2000 });
  }

  @Builder
  brandHeader() {
    Column({ space: 10 }) {
      Image($r('app.media.brand_mark'))
        .width(80)
        .height(80)
        .borderRadius(22)
      Text($r('app.string.app_name'))
        .fontSize(24)
        .fontWeight(FontWeight.Bold)
        .fontColor($r('app.color.text_primary'))
      Text($r('app.string.about_slogan'))
        .fontSize(14)
        .fontColor($r('app.color.text_secondary'))
    }
    .width('100%')
    .padding({ top: 24, bottom: 4 })
  }

  @Builder
  supportCard() {
    CraneCard() {
      DocumentRow({
        icon: $r('sys.symbol.checkmark_circle'),
        title: $r('app.string.about_rate_us'),
        subtitle: $r('app.string.about_rate_hint'),
        tint: $r('app.color.secondary'),
        onTap: () => {
          this.openStore();
        }
      })
      Divider().color($r('app.color.divider')).margin({ left: 46 })
      DocumentRow({
        icon: $r('sys.symbol.paperplane'),
        title: $r('app.string.about_website'),
        subtitle: 'crane.aurvis.com.cn',
        tint: $r('app.color.secondary'),
        onTap: () => {
          this.openUrl(WebLinks.website);
        }
      })
      Divider().color($r('app.color.divider')).margin({ left: 46 })
      DocumentRow({
        icon: $r('sys.symbol.envelope'),
        title: $r('app.string.about_email'),
        subtitle: AppConfig.supportEmail,
        tint: $r('app.color.warning'),
        onTap: () => {
          this.sendMail();
        }
      })
      Divider().color($r('app.color.divider')).margin({ left: 46 })
      DocumentRow({
        icon: $r('sys.symbol.doc_text'),
        title: $r('app.string.profile_service_feedback'),
        subtitle: $r('app.string.about_feedback_hint'),
        tint: $r('app.color.success'),
        onTap: () => {
          this.pathStack.pushPathByName('feedback', '');
        }
      })
    }
  }

  @Builder
  legalCard() {
    CraneCard() {
      ForEach(LEGAL_DOCS, (doc: LegalDoc, index: number) => {
        DocumentRow({
          icon: doc.symbol,
          title: doc.title,
          tint: doc.tint,
          onTap: () => {
            this.pathStack.pushPathByName('online', doc);
          }
        })
        if (index < LEGAL_DOCS.length - 1) {
          Divider().color($r('app.color.divider')).margin({ left: 46 })
        }
      }, (doc: LegalDoc) => doc.slug)
    }
  }

  @Builder
  filingFooter() {
    Column({ space: 4 }) {
      if (/^[0-9]+$/.test(AppConfig.icpCode)) {
        Text(`浙ICP备${AppConfig.icpCode}号`)
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .padding({ left: 8, right: 8, top: 3, bottom: 3 })
          .onClick(() => {
            this.openUrl(WebLinks.icpQuery);
          })
      }
      if (/^[0-9]+$/.test(AppConfig.policeCode)) {
        Text(`浙公网安备${AppConfig.policeCode}号`)
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .padding({ left: 8, right: 8, top: 3, bottom: 3 })
          .onClick(() => {
            this.openUrl(WebLinks.policeQuery());
          })
      }
      Text($r('app.string.about_copyright'))
        .fontSize(12)
        .fontColor($r('app.color.text_tertiary'))
        .margin({ top: 6 })
    }
    .width('100%')
    .alignItems(HorizontalAlign.Center)
    .margin({ top: 4 })
  }

  build() {
    Scroll() {
      Column({ space: 20 }) {
        this.brandHeader()

        Column({ space: 8 }) {
          SectionHeader({ title: $r('app.string.about_section_support') })
          this.supportCard()
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)

        Column({ space: 8 }) {
          SectionHeader({ title: $r('app.string.about_section_legal') })
          this.legalCard()
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)

        this.filingFooter()
      }
      .width('100%')
      .padding({ left: 20, right: 20, bottom: 28 })
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height('100%')
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
  }
}
