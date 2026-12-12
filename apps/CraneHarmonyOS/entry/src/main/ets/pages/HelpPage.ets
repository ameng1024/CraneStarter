import { common, Want } from '@kit.AbilityKit';
import { AppConfig } from 'common';
import { WebLinks } from '../core/WebLinks';
import { CraneCard, DocumentRow, SectionHeader, SettingsRow } from '../components/Common';

class FaqEntry {
  question: Resource;
  answer: Resource;

  constructor(question: Resource, answer: Resource) {
    this.question = question;
    this.answer = answer;
  }
}

/**
 * 帮助中心：常见问题就地展开，最后给一个能直接发邮件的联系入口。
 * 问题与答案都是字符串资源，改文案不用动代码。
 */
@ComponentV2
export struct HelpPage {
  @Require @Param pathStack: NavPathStack;
  @Local expandedIndex: number = -1;

  private faqs: FaqEntry[] = [
    new FaqEntry($r('app.string.help_faq_1_q'), $r('app.string.help_faq_1_a')),
    new FaqEntry($r('app.string.help_faq_2_q'), $r('app.string.help_faq_2_a')),
    new FaqEntry($r('app.string.help_faq_3_q'), $r('app.string.help_faq_3_a')),
    new FaqEntry($r('app.string.help_faq_4_q'), $r('app.string.help_faq_4_a')),
    new FaqEntry($r('app.string.help_faq_5_q'), $r('app.string.help_faq_5_a'))
  ];

  private sendMail(): void {
    const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
    const want: Want = {
      action: 'ohos.want.action.sendToData',
      uri: `mailto:${AppConfig.supportEmail}?subject=${encodeURIComponent('使用问题反馈')}`
    };
    context.startAbility(want).catch(() => {
      this.getUIContext().getPromptAction().showToast({
        message: $r('app.string.help_mail_unavailable'),
        duration: 2000
      });
    });
  }

  @Builder
  faqCard() {
    CraneCard() {
      ForEach(this.faqs, (item: FaqEntry, index: number) => {
        Column({ space: 8 }) {
          Row({ space: 10 }) {
            Text(item.question)
              .fontSize(16)
              .fontColor($r('app.color.text_primary'))
              .layoutWeight(1)
            SymbolGlyph(this.expandedIndex === index ? $r('sys.symbol.chevron_down') : $r('sys.symbol.chevron_right'))
              .fontSize(16)
              .fontColor([$r('app.color.text_tertiary')])
          }
          .width('100%')
          .alignItems(VerticalAlign.Center)

          if (this.expandedIndex === index) {
            Text(item.answer)
              .fontSize(14)
              .fontColor($r('app.color.text_secondary'))
              .lineHeight(22)
              .width('100%')
          }
        }
        .width('100%')
        .padding({ top: 14, bottom: 14 })
        .alignItems(HorizontalAlign.Start)
        .onClick(() => {
          this.expandedIndex = this.expandedIndex === index ? -1 : index;
        })

        if (index < this.faqs.length - 1) {
          Divider().color($r('app.color.divider'))
        }
      }, (item: FaqEntry, index: number) => index.toString())
    }
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        SectionHeader({ title: $r('app.string.help_section_faq') })
        this.faqCard()

        SectionHeader({ title: $r('app.string.help_section_contact') })

        CraneCard() {
          DocumentRow({
            icon: $r('sys.symbol.doc_text'), title: $r('app.string.profile_service_feedback'),
            onTap: () => this.pathStack.pushPathByName('feedback', '')
          })
          Divider().color($r('app.color.divider'))
          DocumentRow({
            icon: $r('sys.symbol.paperplane'), title: $r('app.string.about_website'),
            onTap: () => {
              const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
              const want: Want = { action: 'ohos.want.action.viewData', uri: WebLinks.website };
              context.startAbility(want).catch(() => {
                this.getUIContext().getPromptAction().showToast({ message: $r('app.string.about_link_failed') });
              });
            }
          })
          Divider().color($r('app.color.divider'))
          SettingsRow({
            icon: $r('sys.symbol.envelope'),
            title: $r('app.string.help_contact_title'),
            subtitle: AppConfig.supportEmail,
            tint: $r('app.color.warning'),
            onTap: () => {
              this.sendMail();
            }
          })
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
