import { CraneCard, InfoRow, PrimaryButton } from '../../components/Common';
import { NavArgsParam } from '../Index';

/**
 * 带参跳转示例：参数包在 NavArgsParam 里，页面只接收已经解析好的值。
 * 再跳一次会把步数 +1 压进同一条返回栈。
 */
@ComponentV2
export struct NavArgsDemoPage {
  @Param step: number = 1;
  @Param pathStack: NavPathStack = new NavPathStack();

  build() {
    Scroll() {
      Column({ space: 28 }) {
        CraneCard() {
          InfoRow({ label: $r('app.string.demo_nav_args_source'), value: 'playground' })
          Divider().color($r('app.color.divider'))
          InfoRow({ label: $r('app.string.demo_nav_args_step'), value: this.step.toString() })
        }

        PrimaryButton({
          title: $r('app.string.demo_nav_args_next'),
          onTap: () => {
            this.pathStack.pushPathByName('navArgs', new NavArgsParam(this.step + 1));
          }
        })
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
