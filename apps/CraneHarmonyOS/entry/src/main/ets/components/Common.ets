/**
 * 三端对齐的基础组件：卡片、分区标题、信息行、设置行、状态胶囊。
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
      .fontSize(13)
      .fontWeight(FontWeight.Medium)
      .fontColor($r('app.color.text_secondary'))
      .margin({ top: 10, bottom: 2, left: 4 })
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
        .width(84)
      Blank()
      Text(this.value)
        .fontSize(this.mono ? 12 : 14)
        .fontFamily(this.mono ? 'HarmonyOS Sans Mono' : 'HarmonyOS Sans')
        .fontColor($r('app.color.text_primary'))
        .textAlign(TextAlign.End)
        .maxLines(2)
        .textOverflow({ overflow: TextOverflow.Ellipsis })
        .layoutWeight(1)
    }
    .width('100%')
    .padding({ top: 9, bottom: 9 })
    .alignItems(VerticalAlign.Center)
  }
}

@ComponentV2
export struct SettingsRow {
  @Param icon: Resource = $r('sys.symbol.gearshape');
  @Param title: ResourceStr = '';
  @Param subtitle: ResourceStr = '';
  @Param showChevron: boolean = true;
  @Event onTap: () => void = () => {
  };

  build() {
    Row({ space: 12 }) {
      SymbolGlyph(this.icon)
        .fontSize(20)
        .fontColor([$r('app.color.secondary')])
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
      if (this.showChevron) {
        SymbolGlyph($r('sys.symbol.chevron_right'))
          .fontSize(16)
          .fontColor([$r('app.color.text_tertiary')])
      }
    }
    .width('100%')
    .padding({ top: 13, bottom: 13 })
    .alignItems(VerticalAlign.Center)
    .onClick(() => {
      this.onTap();
    })
  }
}

@ComponentV2
export struct StatusPill {
  @Param text: ResourceStr = '';
  @Param tint: ResourceColor = $r('app.color.accent');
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
