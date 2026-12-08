import { CraneCard, EmptyState } from '../components/Common';

/**
 * 业务页：产品真正的主流程落在这里，直接接服务和路由。
 * 现在先留空态，业务页面定下来后往里填。
 */
@ComponentV2
export struct BusinessPage {
  build() {
    Scroll() {
      Column({ space: 28 }) {
        Column({ space: 4 }) {
          Text($r('app.string.business_title'))
            .fontSize(32)
            .fontWeight(FontWeight.Bold)
            .fontColor($r('app.color.text_primary'))
          Text($r('app.string.business_subtitle'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)
        .margin({ top: 8 })

        CraneCard() {
          EmptyState({
            icon: $r('sys.symbol.briefcase'),
            title: $r('app.string.business_empty_title'),
            message: $r('app.string.business_empty_message')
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
