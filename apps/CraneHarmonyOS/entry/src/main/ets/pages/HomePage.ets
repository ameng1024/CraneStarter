import { AppConfig } from 'common';
import { CraneCard, FeatureRow, InfoRow, SectionHeader, StatusPill } from '../components/Common';

class CapabilityItem {
  icon: Resource;
  title: Resource;
  detail: Resource;

  constructor(icon: Resource, title: Resource, detail: Resource) {
    this.icon = icon;
    this.title = title;
    this.detail = detail;
  }
}

class StepItem {
  index: string;
  title: Resource;
  detail: Resource;

  constructor(index: string, title: Resource, detail: Resource) {
    this.index = index;
    this.title = title;
    this.detail = detail;
  }
}

@ComponentV2
export struct HomePage {
  private capabilities: CapabilityItem[] = [
    new CapabilityItem($r('sys.symbol.gearshape'), $r('app.string.home_capability_config'), $r('app.string.home_capability_config_detail')),
    new CapabilityItem($r('sys.symbol.wifi'), $r('app.string.home_capability_network'), $r('app.string.home_capability_network_detail')),
    new CapabilityItem($r('sys.symbol.externaldrive'), $r('app.string.home_capability_storage'), $r('app.string.home_capability_storage_detail')),
    new CapabilityItem($r('sys.symbol.paintpalette'), $r('app.string.home_capability_design'), $r('app.string.home_capability_design_detail')),
    new CapabilityItem($r('sys.symbol.character'), $r('app.string.home_capability_i18n'), $r('app.string.home_capability_i18n_detail')),
    new CapabilityItem($r('sys.symbol.doc_text'), $r('app.string.home_capability_log'), $r('app.string.home_capability_log_detail'))
  ];

  private steps: StepItem[] = [
    new StepItem('01', $r('app.string.home_step_rename'), $r('app.string.home_step_rename_detail')),
    new StepItem('02', $r('app.string.home_step_business'), $r('app.string.home_step_business_detail')),
    new StepItem('03', $r('app.string.home_step_release'), $r('app.string.home_step_release_detail'))
  ];

  private environmentLabel(): Resource {
    return AppConfig.environment === 'release' ? $r('app.string.env_release') : $r('app.string.env_debug');
  }

  build() {
    Scroll() {
      Column({ space: 14 }) {
        Row({ space: 12 }) {
          Image($r('app.media.brand_mark'))
            .width(52)
            .height(52)
            .borderRadius(16)
          Column({ space: 2 }) {
            Text($r('app.string.home_badge'))
              .fontSize(12)
              .fontColor($r('app.color.accent'))
            Text($r('app.string.app_name'))
              .fontSize(22)
              .fontWeight(FontWeight.Bold)
              .fontColor($r('app.color.text_primary'))
          }
          .alignItems(HorizontalAlign.Start)
          Blank()
        }
        .width('100%')
        .margin({ top: 4 })

        Row({ space: 8 }) {
          StatusPill({
            text: $r('app.string.home_platforms'),
            tint: $r('app.color.secondary'),
            pillBackground: $r('app.color.secondary_soft')
          })
          StatusPill({ text: this.environmentLabel() })
          Blank()
        }
        .width('100%')

        SectionHeader({ title: $r('app.string.home_current_target') })

        CraneCard() {
          InfoRow({ label: $r('app.string.label_environment'), value: this.environmentValue() })
          Divider().color($r('app.color.divider'))
          InfoRow({ label: $r('app.string.label_version'), value: `${AppConfig.versionName} (${AppConfig.versionCode})` })
          Divider().color($r('app.color.divider'))
          InfoRow({ label: $r('app.string.label_bundle_id'), value: AppConfig.bundleName, mono: true })
          Divider().color($r('app.color.divider'))
          InfoRow({ label: $r('app.string.label_api_base'), value: AppConfig.apiBaseUrl, mono: true })
        }

        SectionHeader({ title: $r('app.string.home_capabilities') })

        CraneCard() {
          ForEach(this.capabilities, (item: CapabilityItem, index: number) => {
            FeatureRow({ icon: item.icon, title: item.title, detail: item.detail })
            if (index < this.capabilities.length - 1) {
              Divider().color($r('app.color.divider')).margin({ left: 48 })
            }
          }, (item: CapabilityItem, index: number) => index.toString())
        }

        SectionHeader({ title: $r('app.string.home_next_steps') })

        CraneCard() {
          ForEach(this.steps, (item: StepItem, index: number) => {
            Row({ space: 12 }) {
              Text(item.index)
                .fontSize(12)
                .fontWeight(FontWeight.Bold)
                .fontColor($r('app.color.accent'))
                .width(26)
              Column({ space: 2 }) {
                Text(item.title)
                  .fontSize(15)
                  .fontColor($r('app.color.text_primary'))
                Text(item.detail)
                  .fontSize(12)
                  .fontColor($r('app.color.text_tertiary'))
              }
              .alignItems(HorizontalAlign.Start)
              .layoutWeight(1)
            }
            .width('100%')
            .padding({ top: 8, bottom: 8 })
            .alignItems(VerticalAlign.Center)
            if (index < this.steps.length - 1) {
              Divider().color($r('app.color.divider'))
            }
          }, (item: StepItem, index: number) => index.toString())
        }
      }
      .width('100%')
      .padding({ left: 20, right: 20, top: 16, bottom: 28 })
      .alignItems(HorizontalAlign.Start)
    }
    .width('100%')
    .height('100%')
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
  }

  private environmentValue(): string {
    return AppConfig.environment === 'release' ? 'release' : 'debug';
  }
}
