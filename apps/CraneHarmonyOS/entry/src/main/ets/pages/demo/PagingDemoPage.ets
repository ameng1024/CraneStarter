import { DemoItem, DemoRepository } from '../../data/DemoRepository';
import { CraneCard, QuietButton } from '../../components/Common';

const PAGE_SIZE: number = 20;

/**
 * 分页列表示例：滚到底自动加载下一页，加载中、失败、到底三种尾部状态都在这一页。
 */
@ComponentV2
export struct PagingDemoPage {
  @Local items: DemoItem[] = [];
  @Local page: number = 0;
  @Local loading: boolean = false;
  @Local endReached: boolean = false;
  @Local failed: boolean = false;
  @Local failMode: boolean = false;

  aboutToAppear(): void {
    this.refresh();
  }

  private refresh(): void {
    this.items = [];
    this.page = 0;
    this.endReached = false;
    this.failed = false;
    this.loadMore();
  }

  private loadMore(): void {
    if (this.loading || this.endReached) {
      return;
    }
    this.loading = true;
    this.failed = false;
    DemoRepository.loadPage(this.page + 1, PAGE_SIZE, this.failMode)
      .then((items: DemoItem[]) => {
        if (items.length === 0) {
          this.endReached = true;
        } else {
          this.page = this.page + 1;
          this.items = this.items.concat(items);
        }
        this.loading = false;
      })
      .catch(() => {
        this.failed = true;
        this.loading = false;
      });
  }

  @Builder
  footer() {
    Column({ space: 8 }) {
      if (this.failed) {
        SymbolGlyph($r('sys.symbol.exclamationmark_circle'))
          .fontSize(24)
          .fontColor([$r('app.color.warning')])
        Text($r('app.string.state_error'))
          .fontSize(13)
          .fontColor($r('app.color.text_secondary'))
        QuietButton({
          title: $r('app.string.retry'),
          onTap: () => {
            this.loadMore();
          }
        })
      } else if (this.loading) {
        LoadingProgress()
          .width(24)
          .height(24)
          .color($r('app.color.accent'))
      } else if (this.items.length === 0) {
        Text($r('app.string.empty_title'))
          .fontSize(13)
          .fontColor($r('app.color.text_tertiary'))
      } else if (this.endReached) {
        Text($r('app.string.demo_paging_end'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
      }
    }
    .width('100%')
    .padding({ top: 14, bottom: 14 })
    .alignItems(HorizontalAlign.Center)
  }

  @Builder
  failToggle() {
    Row({ space: 10 }) {
      Text($r('app.string.demo_paging_fail_toggle'))
        .fontSize(14)
        .fontColor($r('app.color.text_primary'))
        .layoutWeight(1)
      Toggle({ type: ToggleType.Switch, isOn: this.failMode })
        .selectedColor($r('app.color.accent'))
        .onChange((isOn: boolean) => {
          // 只改下一次请求的行为，已有列表保留，滚到底才看到失败态。
          this.failMode = isOn;
        })
    }
    .width('100%')
    .height(44)
  }

  build() {
    List({ space: 10 }) {
      ListItem() {
        this.failToggle()
      }

      ForEach(this.items, (item: DemoItem) => {
        ListItem() {
          CraneCard() {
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
            .alignItems(HorizontalAlign.Start)
          }
        }
      }, (item: DemoItem) => item.id.toString())

      ListItem() {
        this.footer()
      }
    }
    .width('100%')
    .height('100%')
    .padding({ left: 20, right: 20 })
    .contentStartOffset(12)
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
    .onReachEnd(() => {
      this.loadMore();
    })
  }
}
