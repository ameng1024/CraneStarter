import { accentColor } from '../core/Accent';
import { AppContainer } from 'common';
import { CraneCard, EmptyState, PrimaryButton } from '../components/Common';

interface FeedbackPayload {
  kind: string;
  content: string;
  contact: string;
  source: string;
}

@ComponentV2
export struct FeedbackPage {
  @Require @Param pathStack: NavPathStack;
  private app: AppContainer = AppContainer.get();
  @Local content: string = '';
  @Local contact: string = '';
  @Local submitting: boolean = false;
  @Local submitted: boolean = false;
  @Local failed: boolean = false;

  @Local kind: number = 0;
  private kinds: string[] = ['功能建议', '产品体验', '账号问题', '其他'];
  private options: SelectOption[] = [
    { value: $r('app.string.me_feedback_suggest') },
    { value: $r('app.string.me_feedback_experience') },
    { value: $r('app.string.me_feedback_account') },
    { value: $r('app.string.me_feedback_other') }
  ];

  private valid(): boolean {
    const count = Array.from(this.content.trim()).length;
    return count >= 8 && count <= 800 && Array.from(this.contact.trim()).length <= 120;
  }

  private submit(): void {
    if (!this.valid() || this.submitting) {
      return;
    }
    this.submitting = true;
    this.failed = false;
    const payload: FeedbackPayload = {
      kind: this.kinds[this.kind], content: this.content.trim(), contact: this.contact.trim(), source: 'harmonyos'
    };
    this.app.api.acknowledge('/api/v1/feedback', payload)
      .then(() => {
        this.submitting = false;
        this.submitted = true;
      })
      .catch(() => {
        this.submitting = false;
        this.failed = true;
      });
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        if (this.app.session.token) {
          Button($r('app.string.ticket_tickets'), { buttonStyle: ButtonStyleMode.TEXTUAL })
            .onClick(() => this.pathStack.pushPathByName('tickets', ''))
        }
        if (this.submitted) {
          CraneCard() {
            EmptyState({
              icon: $r('sys.symbol.checkmark_circle'),
              title: $r('app.string.feedback_success_title'),
              message: $r('app.string.feedback_success_message')
            })
            PrimaryButton({
              title: $r('app.string.feedback_again'),
              onTap: () => {
                this.content = '';
                this.contact = '';
                this.submitted = false;
                this.failed = false;
              }
            })
            .margin({ top: 8 })
          }
        } else {
          Text($r('app.string.feedback_intro'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
            .width('100%')
            .padding({ left: 4, right: 4 })

          CraneCard() {
            Select(this.options).selected(this.kind).value(this.options[this.kind].value)
              .alignSelf(ItemAlign.Start)
              .onSelect((index: number) => { this.kind = index; }).margin({ bottom: 14 })
            Text($r('app.string.feedback_content_label'))
              .fontSize(13)
              .fontColor($r('app.color.text_secondary'))
              .width('100%')

            TextArea({ text: this.content, placeholder: $r('app.string.feedback_content_hint') })
              .width('100%')
              .height(140).maxLength(800)
              .fontSize(15)
              .placeholderColor($r('app.color.text_tertiary'))
              .backgroundColor($r('app.color.surface_muted'))
              .borderRadius(12)
              .padding({ left: 12, right: 12, top: 10, bottom: 10 })
              .margin({ top: 8 })
              .onChange((value: string) => {
                this.content = value;
              })

            Text($r('app.string.feedback_contact_label'))
              .fontSize(13)
              .fontColor($r('app.color.text_secondary'))
              .width('100%')
              .margin({ top: 14 })

            TextInput({ text: this.contact, placeholder: $r('app.string.feedback_contact_hint') })
              .width('100%')
              .fontSize(15)
              .placeholderColor($r('app.color.text_tertiary'))
              .backgroundColor($r('app.color.surface_muted'))
              .borderRadius(12)
              .height(46).maxLength(120)
              .padding({ left: 12, right: 12 })
              .margin({ top: 8 })
              .onChange((value: string) => {
                this.contact = value;
              })

            if (!this.valid()) {
              Text($r('app.string.me_feedback_limit')).fontSize(13).fontColor($r('app.color.text_secondary'))
                .width('100%').margin({ top: 12 })
            }
            if (this.failed) {
              Text($r('app.string.feedback_failed'))
                .fontSize(12)
                .fontColor(accentColor())
                .width('100%')
                .margin({ top: 10 })
            }

            Column() {
              PrimaryButton({
                title: this.submitting ? $r('app.string.feedback_submitting') : $r('app.string.feedback_submit'),
                isEnabled: this.valid() && !this.submitting,
                onTap: () => {
                  this.submit();
                }
              })
            }
            .width('100%')
            .margin({ top: 16 })
          }
        }
      }
      .width('100%')
      .padding({ left: 20, right: 20, top: 8, bottom: 24 })
      .alignItems(HorizontalAlign.Start)
      .enabled(!this.submitting)
    }
    .width('100%')
    .height('100%')
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
    .align(Alignment.Top)
  }
}
