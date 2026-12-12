import { accentColor } from '../core/Accent';

@ComponentV2
export struct GuidePage {
  @Require @Param pathStack: NavPathStack;
  @Local index: number = 0;
  private controller: SwiperController = new SwiperController();

  @Builder
  step(icon: Resource, title: Resource, description: Resource) {
    Column({ space: 22 }) {
      SymbolGlyph(icon).fontSize(80).fontColor([accentColor()])
      Text(title).fontSize(26).fontWeight(FontWeight.Bold).textAlign(TextAlign.Center)
      Text(description).fontSize(16).lineHeight(26).textAlign(TextAlign.Center)
        .fontColor($r('app.color.text_secondary'))
    }.width('100%').padding(26).justifyContent(FlexAlign.Center)
  }

  build() {
    Column({ space: 24 }) {
      Button($r('app.string.me_skip'), { buttonStyle: ButtonStyleMode.TEXTUAL })
        .fontColor($r('app.color.text_secondary')).alignSelf(ItemAlign.End)
        .onClick(() => this.pathStack.pop())
      Swiper(this.controller) {
        this.step($r('sys.symbol.person'), $r('app.string.me_intro_title'), $r('app.string.me_intro'))
        this.step($r('sys.symbol.lock'), $r('app.string.me_security'), $r('app.string.me_security_intro'))
        this.step($r('sys.symbol.bell'), $r('app.string.me_messages'), $r('app.string.me_message_intro'))
      }
      .loop(false).layoutWeight(1).width('100%')
      .indicator(Indicator.dot().selectedColor(accentColor()))
      .onChange((index: number) => { this.index = index; })
      Button(this.index === 2 ? $r('app.string.me_start') : $r('app.string.me_next'))
        .width('100%').backgroundColor(accentColor()).onClick(() => {
          if (this.index === 2) {
            this.pathStack.pop();
          } else {
            this.controller.showNext();
          }
        })
    }.padding(20).height('100%').width('100%')
  }
}
