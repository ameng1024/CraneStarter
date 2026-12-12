import { accentColor } from '../core/Accent';
import { LegalDoc, LEGAL_DOCS } from '../core/WebLinks';

@ComponentV2
export struct AuthAgreementRow {
  @Param pathStack: NavPathStack = new NavPathStack();
  @Param quick: boolean = false;
  @Param busy: boolean = false;
  @Param agreed: boolean = false;
  @Event onToggle: (value: boolean) => void = () => {
  };

  private openDocument(slug: string): void {
    const document = LEGAL_DOCS.find(item => item.slug === slug);
    if (document !== undefined) {
      this.pathStack.pushPathByName('online', document);
    }
  }

  build() {
    Row({ space: 6 }) {
      Checkbox({ name: 'auth-agreement' })
        .select(this.agreed)
        .shape(CheckBoxShape.ROUNDED_SQUARE)
        .enabled(!this.busy)
        .width(20)
        .height(20)
        .selectedColor(accentColor())
        .onChange((value: boolean) => {
          this.onToggle(value);
        })

      Flex({ wrap: FlexWrap.Wrap, alignItems: ItemAlign.Center, justifyContent: FlexAlign.Start }) {
        Text($r('app.string.auth_agreement_prefix'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
        if (this.quick) {
          Text($r('app.string.hw_terms'))
            .fontSize(12)
            .fontColor(accentColor())
            .onClick(() => {
              this.pathStack.pushPathByName('online', new LegalDoc('huawei-auth',
                $r('app.string.hw_terms_title'), $r('sys.symbol.doc_text'), accentColor()));
            })
        }
        Text($r('app.string.auth_agreement_terms'))
          .fontSize(12)
          .fontColor(accentColor())
          .onClick(() => {
            this.openDocument('user-agreement');
          })
        Text($r('app.string.auth_agreement_and'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
        Text($r('app.string.auth_agreement_privacy'))
          .fontSize(12)
          .fontColor(accentColor())
          .onClick(() => {
            this.openDocument('privacy-policy');
          })
      }
      .layoutWeight(1)
    }
    .width('100%')
    .alignItems(VerticalAlign.Center)
  }
}
