import { CraneCard, QuietButton } from '../../components/Common';

/**
 * 结果回传示例：选一个值，返回上一页时由上一页的 onPop 回调接收。
 */
@ComponentV2
export struct NavResultDemoPage {
  @Param pathStack: NavPathStack = new NavPathStack();
  private options: string[] = ['A', 'B', 'C'];

  build() {
    Scroll() {
      Column({ space: 28 }) {
        CraneCard() {
          Text($r('app.string.demo_nav_result_hint'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
            .width('100%')

          ForEach(this.options, (value: string) => {
            Column() {
              QuietButton({
                title: $r('app.string.demo_nav_result_option', value),
                onTap: () => {
                  this.pathStack.pop(value, true);
                }
              })
            }
            .width('100%')
            .margin({ top: 10 })
          }, (value: string) => value)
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
