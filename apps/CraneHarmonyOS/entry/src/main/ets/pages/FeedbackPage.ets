import { AppConfig, AppContainer } from 'common';
import { CraneCard, EmptyState, PrimaryButton } from '../components/Common';

class FeedbackPayload {
  content: string;
  contact: string;
  platform: string;
  appVersion: string;

  constructor(content: string, contact: string, platform: string, appVersion: string) {
    this.content = content;
    this.contact = contact;
    this.platform = platform;
    this.appVersion = appVersion;
  }
}

class FeedbackAck {
  id: string = '';
}

/**
 * 意见反馈：描述 + 联系方式，提交走 `POST /api/v1/feedback`。
 * 成功后切成功态，失败只提示重试，不丢用户已经写的内容。
 */
@ComponentV2
export struct FeedbackPage {
  @Local content: string = '';
  @Local contact: string = '';
  @Local submitting: boolean = false;
  @Local submitted: boolean = false;
  @Local failed: boolean = false;
  private api = AppContainer.get().api;

  private submit(): void {
    if (this.content.trim().length === 0 || this.submitting) {
      return;
    }
    this.submitting = true;
    this.failed = false;
    const payload = new FeedbackPayload(
      this.content.trim(),
      this.contact.trim(),
      'harmonyos',
      `${AppConfig.versionName} (${AppConfig.versionCode})`
    );
    this.api.post<FeedbackAck>('/api/v1/feedback', payload)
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
            Text($r('app.string.feedback_content_label'))
              .fontSize(13)
              .fontColor($r('app.color.text_secondary'))
              .width('100%')

            TextArea({ text: this.content, placeholder: $r('app.string.feedback_content_hint') })
              .width('100%')
              .height(140)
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
              .height(46)
              .padding({ left: 12, right: 12 })
              .margin({ top: 8 })
              .onChange((value: string) => {
                this.contact = value;
              })

            if (this.failed) {
              Text($r('app.string.feedback_failed'))
                .fontSize(12)
                .fontColor($r('app.color.accent'))
                .width('100%')
                .margin({ top: 10 })
            }

            Column() {
              PrimaryButton({
                title: this.submitting ? $r('app.string.feedback_submitting') : $r('app.string.feedback_submit'),
                isEnabled: this.content.trim().length > 0 && !this.submitting,
                onTap: () => {
                  this.submit();
                }
              })
            }
            .width('100%')
            .margin({ top: 16 })
          }

          Text($r('app.string.feedback_footer'))
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
            .width('100%')
            .padding({ left: 4, right: 4 })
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
