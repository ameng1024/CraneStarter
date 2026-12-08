import { CraneCard, EmptyState } from '../components/Common';

/**
 * 组件页：按钮、表单、卡片、状态页这些通用件的陈列位，按分类铺。
 * 现在先留空态，接入组件库后直接往这里加卡片。
 */
@ComponentV2
export struct ComponentsPage {
  build() {
    Scroll() {
      Column({ space: 28 }) {
        Column({ space: 4 }) {
          Text($r('app.string.components_title'))
            .fontSize(32)
            .fontWeight(FontWeight.Bold)
            .fontColor($r('app.color.text_primary'))
          Text($r('app.string.components_subtitle'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
        }
        .width('100%')
        .alignItems(HorizontalAlign.Start)
        .margin({ top: 8 })

        CraneCard() {
          EmptyState({
            icon: $r('sys.symbol.square_grid_2x2'),
            title: $r('app.string.components_empty_title'),
            message: $r('app.string.components_empty_message')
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
