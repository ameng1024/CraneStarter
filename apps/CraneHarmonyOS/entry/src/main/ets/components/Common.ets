import { accentColor } from '../core/Accent';
/**
 * 三端对齐的基础组件：卡片、分区标题、信息行、设置行、示例行、状态胶囊、空态与主按钮。
 * 页面只组合这些块，不各自重画一遍。
 */

@ComponentV2
export struct CraneCard {
  @Builder
  emptyContent() {
  }

  @BuilderParam content: () => void = this.emptyContent;

  build() {
    Column() {
      this.content()
    }
    .width('100%')
    .padding(18)
    .backgroundColor($r('app.color.surface'))
    .borderRadius(20)
    .border({ width: 1, color: $r('app.color.divider') })
  }
}

@ComponentV2
export struct SectionHeader {
  @Param title: ResourceStr = '';

  build() {
    Text(this.title)
      .width('100%')
      .fontSize(12)
      .fontWeight(FontWeight.Medium)
      .letterSpacing(0.4)
      .fontColor($r('app.color.text_secondary'))
      .margin({ top: 6, bottom: 4, left: 4 })
  }
}

@ComponentV2
export struct InfoRow {
  @Param label: ResourceStr = '';
  @Param value: string = '';
  @Param mono: boolean = false;

  build() {
    Row({ space: 12 }) {
      Text(this.label)
        .fontSize(14)
        .fontColor($r('app.color.text_secondary'))
        .constraintSize({ maxWidth: '45%' })
      Text(this.value)
        .fontSize(this.mono ? 13 : 14)
        .fontFamily(this.mono ? 'HarmonyOS Sans Mono' : 'HarmonyOS Sans')
        .fontColor($r('app.color.text_primary'))
        .textAlign(TextAlign.End)
        .maxLines(2)
        .textOverflow({ overflow: TextOverflow.Ellipsis })
        .layoutWeight(1)
    }
    .width('100%')
    .padding({ top: 11, bottom: 11 })
    .alignItems(VerticalAlign.Center)
  }
}

@ComponentV2
export struct SettingsRow {
  @Param icon: Resource = $r('sys.symbol.gearshape');
  @Param title: ResourceStr = '';
  @Param subtitle: ResourceStr = '';
  @Param tint: ResourceColor = $r('app.color.secondary');
  @Param showChevron: boolean = true;
  @Param trailingText: string = '';
  @Event onTap: () => void = () => {
  };
  @Local pressed: boolean = false;

  build() {
    Row({ space: 12 }) {
      SymbolGlyph(this.icon)
        .fontSize(20)
        .fontColor([this.tint])
        .width(28)
      Column({ space: 3 }) {
        Text(this.title)
          .fontSize(16)
          .fontColor($r('app.color.text_primary'))
        if (this.subtitle !== '') {
          Text(this.subtitle)
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
            .maxLines(2)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
        }
      }
      .alignItems(HorizontalAlign.Start)
      .layoutWeight(1)
      if (this.trailingText !== '') {
        Text(this.trailingText)
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
      }
      if (this.showChevron) {
        SymbolGlyph($r('sys.symbol.chevron_right'))
          .fontSize(16)
          .fontColor([$r('app.color.text_tertiary')])
      }
    }
    .width('100%')
    .padding({ top: 14, bottom: 14 })
    .alignItems(VerticalAlign.Center)
    .opacity(this.pressed ? 0.55 : 1)
    .accessibilityGroup(true)
    .onTouch((event: TouchEvent) => {
      if (event.type === TouchType.Down) {
        this.pressed = true;
      } else if (event.type === TouchType.Up || event.type === TouchType.Cancel) {
        this.pressed = false;
      }
    })
    .onClick(() => {
      this.onTap();
    })
  }
}

/**
 * 能力页的示例行：左侧色块图标 + 标题/副标题 + 右侧箭头。
 * 与 SettingsRow 分开，是因为它的图标带底色、行高更松。
 */
@ComponentV2
export struct DemoRow {
  @Param icon: Resource = $r('sys.symbol.doc_text');
  @Param title: ResourceStr = '';
  @Param subtitle: ResourceStr = '';
  @Param tint: ResourceColor = $r('app.color.secondary');
  @Param tintBackground: ResourceColor = $r('app.color.secondary_soft');
  @Event onTap: () => void = () => {
  };
  @Local pressed: boolean = false;

  build() {
    Row({ space: 14 }) {
      Stack() {
        SymbolGlyph(this.icon)
          .fontSize(18)
          .fontColor([this.tint])
      }
      .width(36)
      .height(36)
      .backgroundColor(this.tintBackground)
      .borderRadius(11)

      Column({ space: 2 }) {
        Text(this.title)
          .fontSize(16)
          .fontColor($r('app.color.text_primary'))
          .maxLines(1)
          .textOverflow({ overflow: TextOverflow.Ellipsis })
        if (this.subtitle !== '') {
          Text(this.subtitle)
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
            .maxLines(2)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
        }
      }
      .alignItems(HorizontalAlign.Start)
      .layoutWeight(1)

      SymbolGlyph($r('sys.symbol.chevron_right'))
        .fontSize(16)
        .fontColor([$r('app.color.text_tertiary')])
    }
    .width('100%')
    .padding({ top: 11, bottom: 11 })
    .alignItems(VerticalAlign.Center)
    .opacity(this.pressed ? 0.55 : 1)
    .accessibilityGroup(true)
    .onTouch((event: TouchEvent) => {
      if (event.type === TouchType.Down) {
        this.pressed = true;
      } else if (event.type === TouchType.Up || event.type === TouchType.Cancel) {
        this.pressed = false;
      }
    })
    .onClick(() => {
      this.onTap();
    })
  }
}

@ComponentV2
export struct StatusPill {
  @Param text: ResourceStr = '';
  @Param tint: ResourceColor = accentColor();
  @Param pillBackground: ResourceColor = $r('app.color.surface_muted');

  build() {
    Text(this.text)
      .fontSize(12)
      .fontWeight(FontWeight.Medium)
      .fontColor(this.tint)
      .backgroundColor(this.pillBackground)
      .borderRadius(999)
      .padding({ left: 12, right: 12, top: 6, bottom: 6 })
  }
}

@ComponentV2
export struct FeatureRow {
  @Param icon: Resource = $r('sys.symbol.doc_text');
  @Param title: ResourceStr = '';
  @Param detail: ResourceStr = '';

  build() {
    Row({ space: 12 }) {
      Stack() {
        SymbolGlyph(this.icon)
          .fontSize(18)
          .fontColor([$r('app.color.secondary')])
      }
      .width(36)
      .height(36)
      .backgroundColor($r('app.color.secondary_soft'))
      .borderRadius(12)
      Column({ space: 2 }) {
        Text(this.title)
          .fontSize(15)
          .fontColor($r('app.color.text_primary'))
        Text(this.detail)
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
      }
      .alignItems(HorizontalAlign.Start)
      .layoutWeight(1)
    }
    .width('100%')
    .padding({ top: 8, bottom: 8 })
    .alignItems(VerticalAlign.Center)
  }
}

/** 空态：图标 + 标题 + 说明，组件页、业务页、反馈成功页共用。 */
@ComponentV2
export struct EmptyState {
  @Param icon: Resource = $r('sys.symbol.square_dashed');
  @Param title: ResourceStr = '';
  @Param message: ResourceStr = '';

  build() {
    Column({ space: 6 }) {
      Stack() {
        SymbolGlyph(this.icon)
          .fontSize(26)
          .fontColor([$r('app.color.text_secondary')])
      }
      .width(64)
      .height(64)
      .borderRadius(32)
      .backgroundColor($r('app.color.surface_muted'))
      .margin({ bottom: 10 })

      Text(this.title)
        .fontSize(16)
        .fontWeight(FontWeight.Medium)
        .fontColor($r('app.color.text_primary'))
        .textAlign(TextAlign.Center)
      Text(this.message)
        .fontSize(13)
        .fontColor($r('app.color.text_secondary'))
        .textAlign(TextAlign.Center)
        .lineHeight(21)
    }
    .width('100%')
    .padding({ top: 6, bottom: 10, left: 4, right: 4 })
    .alignItems(HorizontalAlign.Center)
  }
}

@ComponentV2
export struct PrimaryButton {
  @Param title: ResourceStr = '';
  @Param isEnabled: boolean = true;
  @Local pressed: boolean = false;
  @Event onTap: () => void = () => {
  };

  build() {
    Text(this.title)
      .width('100%')
      .fontSize(16)
      .fontWeight(FontWeight.Medium)
      .fontColor(this.isEnabled ? $r('app.color.on_accent') : $r('app.color.text_secondary'))
      .textAlign(TextAlign.Center)
      .padding({ top: 14, bottom: 14 })
      .backgroundColor(this.isEnabled ? accentColor() : $r('app.color.surface_muted'))
      .borderRadius(14)
      .opacity(this.isEnabled ? (this.pressed ? 0.75 : 1) : 0.9)
      .onTouch((event: TouchEvent) => {
        this.pressed = event.type === TouchType.Down;
      })
      .onClick(() => {
        if (this.isEnabled) {
          this.onTap();
        }
      })
  }
}

/** 次要按钮：描边款，和主按钮并排使用。 */
@ComponentV2
export struct QuietButton {
  @Param title: ResourceStr = '';
  @Param destructive: boolean = false;
  @Param isEnabled: boolean = true;
  @Local pressed: boolean = false;
  @Event onTap: () => void = () => {
  };

  build() {
    Text(this.title)
      .width('100%')
      .fontSize(15)
      .fontColor(this.destructive ? $r('app.color.warning') : $r('app.color.text_primary'))
      .textAlign(TextAlign.Center)
      .padding({ top: 13, bottom: 13 })
      .backgroundColor($r('app.color.surface'))
      .borderRadius(14)
      .border({ width: 1, color: $r('app.color.divider') })
      .opacity(this.isEnabled ? (this.pressed ? 0.75 : 1) : 0.9)
      .onTouch((event: TouchEvent) => {
        this.pressed = event.type === TouchType.Down;
      })
      .onClick(() => {
        if (this.isEnabled) {
          this.onTap();
        }
      })
  }
}

/**
 * 关于页的入口行：34vp 圆角底块 + 同色图标，和「支持与反馈」「法律与合规」两段卡片同一个节奏。
 * 底块用同色 12% 透明度叠加，深浅色模式都跟着走。
 */
@ComponentV2
export struct DocumentRow {
  @Param icon: Resource = $r('sys.symbol.doc_text');
  @Param title: ResourceStr = '';
  @Param subtitle: ResourceStr = '';
  @Param tint: ResourceColor = $r('app.color.secondary');
  @Param showChevron: boolean = true;
  @Event onTap: () => void = () => {
  };
  @Local pressed: boolean = false;

  build() {
    Row({ space: 12 }) {
      Stack() {
        Column()
          .width(34)
          .height(34)
          .borderRadius(10)
          .backgroundColor(this.tint)
          .opacity(0.12)
        SymbolGlyph(this.icon)
          .fontSize(18)
          .fontColor([this.tint])
      }
      .width(34)
      .height(34)

      Column({ space: 3 }) {
        Text(this.title)
          .fontSize(16)
          .fontColor($r('app.color.text_primary'))
          .maxLines(1)
          .textOverflow({ overflow: TextOverflow.Ellipsis })
        if (this.subtitle !== '') {
          Text(this.subtitle)
            .fontSize(12)
            .fontColor($r('app.color.text_tertiary'))
            .maxLines(2)
            .textOverflow({ overflow: TextOverflow.Ellipsis })
        }
      }
      .alignItems(HorizontalAlign.Start)
      .layoutWeight(1)

      if (this.showChevron) {
        SymbolGlyph($r('sys.symbol.chevron_right'))
          .fontSize(16)
          .fontColor([$r('app.color.text_tertiary')])
      }
    }
    .width('100%')
    .padding({ top: 12, bottom: 12 })
    .alignItems(VerticalAlign.Center)
    .opacity(this.pressed ? 0.55 : 1)
    .accessibilityGroup(true)
    .onTouch((event: TouchEvent) => {
      if (event.type === TouchType.Down) {
        this.pressed = true;
      } else if (event.type === TouchType.Up || event.type === TouchType.Cancel) {
        this.pressed = false;
      }
    })
    .onClick(() => {
      this.onTap();
    })
  }
}
