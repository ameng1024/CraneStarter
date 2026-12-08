import { DemoItem, DemoRepository } from '../../data/DemoRepository';
import { CraneCard, QuietButton } from '../../components/Common';

const STATE_LOADING: string = 'loading';
const STATE_SUCCESS: string = 'success';
const STATE_EMPTY: string = 'empty';
const STATE_ERROR: string = 'error';

/**
 * 网络与状态示例：一次请求的加载、成功、失败、空数据四态都在这一页。
 * 请求走 DemoRepository 模拟，换成真接口时只改 Repository。
 */
@ComponentV2
export struct NetworkDemoPage {
  @Local state: string = STATE_LOADING;
  @Local items: DemoItem[] = [];
  @Local simulateEmpty: boolean = false;

  aboutToAppear(): void {
    this.load(false);
  }

  private load(shouldFail: boolean): void {
    this.state = STATE_LOADING;
    DemoRepository.fetchOverview(shouldFail, this.simulateEmpty)
      .then((items: DemoItem[]) => {
        this.items = items;
        this.state = items.length === 0 ? STATE_EMPTY : STATE_SUCCESS;
      })
      .catch(() => {
        this.state = STATE_ERROR;
      });
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        Row({ space: 10 }) {
          Column() {
            QuietButton({
              title: $r('app.string.demo_network_success'),
              onTap: () => {
                this.load(false);
              }
            })
          }
          .layoutWeight(1)

          Column() {
            QuietButton({
              title: $r('app.string.demo_network_fail'),
              destructive: true,
              onTap: () => {
                this.load(true);
              }
            })
          }
          .layoutWeight(1)
        }
        .width('100%')

        CraneCard() {
          if (this.state === STATE_LOADING) {
            Column({ space: 10 }) {
              LoadingProgress()
                .width(28)
                .height(28)
                .color($r('app.color.accent'))
              Text($r('app.string.state_loading'))
                .fontSize(13)
                .fontColor($r('app.color.text_tertiary'))
            }
            .width('100%')
            .padding({ top: 24, bottom: 24 })
            .alignItems(HorizontalAlign.Center)
          } else if (this.state === STATE_ERROR) {
            Column({ space: 10 }) {
              SymbolGlyph($r('sys.symbol.exclamationmark_circle'))
                .fontSize(28)
                .fontColor([$r('app.color.warning')])
              Text($r('app.string.state_error'))
                .fontSize(14)
                .fontColor($r('app.color.text_secondary'))
              Column() {
                QuietButton({
                  title: $r('app.string.retry'),
                  onTap: () => {
                    this.load(false);
                  }
                })
              }
              .width(140)
              .margin({ top: 4 })
            }
            .width('100%')
            .padding({ top: 20, bottom: 20 })
            .alignItems(HorizontalAlign.Center)
          } else if (this.state === STATE_EMPTY) {
            Column({ space: 8 }) {
              SymbolGlyph($r('sys.symbol.square_dashed'))
                .fontSize(28)
                .fontColor([$r('app.color.text_tertiary')])
              Text($r('app.string.empty_title'))
                .fontSize(14)
                .fontColor($r('app.color.text_secondary'))
            }
            .width('100%')
            .padding({ top: 24, bottom: 24 })
            .alignItems(HorizontalAlign.Center)
          } else {
            ForEach(this.items, (item: DemoItem, index: number) => {
              Column({ space: 3 }) {
                Text(item.title)
                  .fontSize(16)
                  .fontColor($r('app.color.text_primary'))
                  .width('100%')
                Text(item.detail)
                  .fontSize(12)
                  .fontColor($r('app.color.text_tertiary'))
                  .width('100%')
              }
              .width('100%')
              .padding({ top: 8, bottom: 8 })
              .alignItems(HorizontalAlign.Start)

              if (index < this.items.length - 1) {
                Divider().color($r('app.color.divider'))
              }
            }, (item: DemoItem) => item.id.toString())
          }
        }

        CraneCard() {
          Row({ space: 12 }) {
            Text($r('app.string.demo_network_empty_toggle'))
              .fontSize(15)
              .fontColor($r('app.color.text_primary'))
              .layoutWeight(1)
            Toggle({ type: ToggleType.Switch, isOn: this.simulateEmpty })
              .selectedColor($r('app.color.accent'))
              .onChange((isOn: boolean) => {
                this.simulateEmpty = isOn;
              })
          }
          .width('100%')
          .alignItems(VerticalAlign.Center)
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
