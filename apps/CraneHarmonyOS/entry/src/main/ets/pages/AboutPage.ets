import { AppConfig } from 'common';
import { CraneCard, InfoRow } from '../components/Common';

@ComponentV2
export struct AboutPage {
  build() {
    Scroll() {
      Column({ space: 28 }) {
        Column({ space: 10 }) {
          Image($r('app.media.brand_mark'))
            .width(76)
            .height(76)
            .borderRadius(20)
          Text($r('app.string.app_name'))
            .fontSize(24)
            .fontWeight(FontWeight.Bold)
            .fontColor($r('app.color.text_primary'))
          Text($r('app.string.about_tagline'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
        }
        .width('100%')
        .padding({ top: 28, bottom: 8 })

        CraneCard() {
          InfoRow({ label: $r('app.string.about_version'), value: `${AppConfig.versionName} (${AppConfig.versionCode})` })
          Divider().color($r('app.color.divider'))
          InfoRow({ label: $r('app.string.about_environment'), value: AppConfig.environment })
          Divider().color($r('app.color.divider'))
          InfoRow({ label: $r('app.string.about_bundle_id'), value: AppConfig.bundleName, mono: true })
          Divider().color($r('app.color.divider'))
          InfoRow({ label: $r('app.string.about_api_base'), value: AppConfig.apiBaseUrl, mono: true })
        }

        Text($r('app.string.about_description'))
          .fontSize(14)
          .fontColor($r('app.color.text_secondary'))
          .lineHeight(22)
          .width('100%')
          .padding({ left: 4, right: 4 })

        Text($r('app.string.about_copyright'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')
          .textAlign(TextAlign.Center)
          .margin({ top: 12 })
      }
      .width('100%')
      .padding({ left: 20, right: 20, bottom: 32 })
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height('100%')
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
  }
}
