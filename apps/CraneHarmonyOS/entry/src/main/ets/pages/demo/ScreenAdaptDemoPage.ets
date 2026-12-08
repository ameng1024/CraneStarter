import { bp, breakpointRuleText, BreakpointType, resolveBreakpoint } from '../../core/Breakpoints';
import { CraneCard, InfoRow, SectionHeader, StatusPill } from '../../components/Common';

/**
 * 屏幕适配示例：断点只看当前窗口宽度，不看设备型号。
 * 窗口宽度由首页（Index）监听 windowSizeChange 后传进来，页面只负责按断点排版。
 */
@ComponentV2
export struct ScreenAdaptDemoPage {
  @Param widthVp: number = 360;

  private breakpoint(): BreakpointType {
    return resolveBreakpoint(this.widthVp);
  }

  private tintOf(type: BreakpointType): ResourceColor {
    if (type === BreakpointType.XS) {
      return $r('app.color.warning');
    }
    if (type === BreakpointType.SM) {
      return $r('app.color.accent');
    }
    if (type === BreakpointType.MD) {
      return $r('app.color.secondary');
    }
    return $r('app.color.success');
  }

  private gridColumns(): number {
    return bp(this.widthVp, { xs: 1, sm: 2, md: 3, lg: 4 });
  }

  private listColumns(): number {
    return bp(this.widthVp, { sm: 1, md: 2, lg: 2 });
  }

  private titleSize(): number {
    return bp(this.widthVp, { xs: 16, sm: 18, md: 24, lg: 28 });
  }

  private tileSize(): number {
    return bp(this.widthVp, { xs: 80, sm: 80, md: 96, lg: 120 });
  }

  private trackTemplate(columns: number): string {
    let template: string = '1fr';
    for (let i: number = 1; i < columns; i++) {
      template += ' 1fr';
    }
    return template;
  }

  @Builder
  summaryCard() {
    CraneCard() {
      Column({ space: 10 }) {
        Row() {
          Text($r('app.string.demo_screen_adapt_current'))
            .fontSize(15)
            .fontColor($r('app.color.text_primary'))
          Blank()
          StatusPill({ text: this.breakpoint(), tint: this.tintOf(this.breakpoint()) })
        }
        .width('100%')
        .alignItems(VerticalAlign.Center)

        InfoRow({
          label: $r('app.string.demo_screen_adapt_window_width'),
          value: `${Math.round(this.widthVp)} vp`,
          mono: true
        })
        InfoRow({
          label: $r('app.string.demo_screen_adapt_rule'),
          value: breakpointRuleText()
        })

        Text($r('app.string.demo_screen_adapt_note'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')
      }
      .alignItems(HorizontalAlign.Start)
    }
  }

  @Builder
  gridCard() {
    CraneCard() {
      Column({ space: 12 }) {
        Text($r('app.string.demo_screen_adapt_grid_hint', this.gridColumns()))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')

        Grid() {
          ForEach([1, 2, 3, 4, 5, 6, 7, 8], (index: number) => {
            GridItem() {
              Text(index.toString())
                .fontSize(15)
                .fontColor($r('app.color.text_primary'))
                .textAlign(TextAlign.Center)
                .width('100%')
                .height(56)
                .borderRadius(12)
                .backgroundColor($r('app.color.secondary_soft'))
            }
          }, (index: number) => index.toString())
        }
        .columnsTemplate(this.trackTemplate(this.gridColumns()))
        .columnsGap(8)
        .rowsGap(8)
        .width('100%')
      }
      .alignItems(HorizontalAlign.Start)
    }
  }

  @Builder
  listCard() {
    CraneCard() {
      Column({ space: 12 }) {
        Text($r('app.string.demo_screen_adapt_list_hint', this.listColumns()))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')

        Grid() {
          ForEach([1, 2, 3, 4], (index: number) => {
            GridItem() {
              Text($r('app.string.demo_screen_adapt_item', index))
                .fontSize(15)
                .fontColor($r('app.color.text_secondary'))
                .width('100%')
                .padding({ left: 12, right: 12, top: 14, bottom: 14 })
                .borderRadius(12)
                .backgroundColor($r('app.color.surface_muted'))
            }
          }, (index: number) => index.toString())
        }
        .columnsTemplate(this.trackTemplate(this.listColumns()))
        .columnsGap(8)
        .rowsGap(8)
        .width('100%')
      }
      .alignItems(HorizontalAlign.Start)
    }
  }

  @Builder
  textCard() {
    CraneCard() {
      Column({ space: 12 }) {
        Text($r('app.string.demo_screen_adapt_text_hint'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')

        Text($r('app.string.demo_screen_adapt_sample_text'))
          .fontSize(this.titleSize())
          .fontWeight(FontWeight.Medium)
          .fontColor($r('app.color.text_primary'))
          .width('100%')

        Text($r('app.string.demo_screen_adapt_size_hint', this.tileSize()))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')

        Row() {
          Blank()
          Text(this.breakpoint())
            .fontSize(13)
            .fontColor($r('app.color.accent'))
            .textAlign(TextAlign.Center)
            .width(this.tileSize())
            .height(this.tileSize())
            .borderRadius(20)
            .backgroundColor($r('app.color.secondary_soft'))
          Blank()
        }
        .width('100%')
      }
      .alignItems(HorizontalAlign.Start)
    }
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        this.summaryCard()

        SectionHeader({ title: $r('app.string.demo_screen_adapt_grid_section') })
        this.gridCard()

        SectionHeader({ title: $r('app.string.demo_screen_adapt_list_section') })
        this.listCard()

        SectionHeader({ title: $r('app.string.demo_screen_adapt_text_section') })
        this.textCard()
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
    .accessibilityGroup(true)
  }
}
