import { AppContainer, FileCache, formatBytes } from 'common';
import { CraneCard, InfoRow, PrimaryButton, QuietButton } from '../../components/Common';

const COUNTER_KEY: string = 'demo.counter';
const FILE_NAME: string = 'demo.txt';

/**
 * 本地存储示例：Preferences 存计数，FileCache 存文本文件，两者都从容器拿、不 new。
 */
@ComponentV2
export struct StorageDemoPage {
  @Local counter: number = 0;
  @Local fileContent: string = '';
  @Local cacheSize: string = '0 B';
  private container: AppContainer = AppContainer.get();

  aboutToAppear(): void {
    this.container.preferences.getString(COUNTER_KEY, '0').then((saved: string) => {
      const value = Number.parseInt(saved, 10);
      this.counter = Number.isNaN(value) ? 0 : value;
    });
    this.refreshCache();
  }

  private refreshCache(): void {
    FileCache.size().then((bytes: number) => {
      this.cacheSize = formatBytes(bytes);
    });
  }

  private saveCounter(value: number): void {
    this.counter = value;
    this.container.preferences.putString(COUNTER_KEY, value.toString());
  }

  private writeFile(): void {
    const text = `CraneStarter 缓存文件 ${Date.now()}`;
    FileCache.writeText(FILE_NAME, text).then(() => {
      this.fileContent = text;
      this.refreshCache();
    });
  }

  private readFile(): void {
    FileCache.readText(FILE_NAME).then((text: string | undefined) => {
      this.fileContent = text === undefined ? '' : text;
      this.refreshCache();
    });
  }

  private clearCache(): void {
    FileCache.clear().then(() => {
      this.fileContent = '';
      this.refreshCache();
      this.getUIContext().getPromptAction().showToast({ message: $r('app.string.cache_cleared'), duration: 2000 });
    });
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        CraneCard() {
          Text($r('app.string.demo_storage_counter'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
            .width('100%')
          Text(this.counter.toString())
            .fontSize(34)
            .fontWeight(FontWeight.Bold)
            .fontColor($r('app.color.accent'))
            .width('100%')
            .margin({ top: 4, bottom: 6 })

          Row({ space: 10 }) {
            Column() {
              PrimaryButton({
                title: $r('app.string.demo_storage_increment'),
                onTap: () => {
                  this.saveCounter(this.counter + 1);
                }
              })
            }
            .layoutWeight(1)

            Column() {
              QuietButton({
                title: $r('app.string.demo_storage_reset'),
                onTap: () => {
                  this.saveCounter(0);
                }
              })
            }
            .layoutWeight(1)
          }
          .width('100%')
        }

        CraneCard() {
          Text($r('app.string.demo_storage_file'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
            .width('100%')
          InfoRow({ label: $r('app.string.label_size'), value: this.cacheSize })
          Text(this.fileContent.length === 0 ? '' : this.fileContent)
            .fontSize(14)
            .fontColor($r('app.color.text_primary'))
            .width('100%')
            .margin({ top: 6 })
          if (this.fileContent.length === 0) {
            Text($r('app.string.demo_storage_file_empty'))
              .fontSize(14)
              .fontColor($r('app.color.text_tertiary'))
              .width('100%')
              .margin({ top: 6 })
          }

          Row({ space: 10 }) {
            Column() {
              QuietButton({
                title: $r('app.string.demo_storage_write'),
                onTap: () => {
                  this.writeFile();
                }
              })
            }
            .layoutWeight(1)

            Column() {
              QuietButton({
                title: $r('app.string.demo_storage_read'),
                onTap: () => {
                  this.readFile();
                }
              })
            }
            .layoutWeight(1)
          }
          .width('100%')
          .margin({ top: 12 })

          Column() {
            QuietButton({
              title: $r('app.string.extension_clear_cache'),
              destructive: true,
              onTap: () => {
                this.clearCache();
              }
            })
          }
          .width('100%')
          .margin({ top: 8 })
        }

        CraneCard() {
          Row({ space: 12 }) {
            Column({ space: 3 }) {
              Text($r('app.string.demo_storage_login'))
                .fontSize(16)
                .fontColor($r('app.color.text_primary'))
              Text($r('app.string.demo_storage_session'))
                .fontSize(12)
                .fontColor($r('app.color.text_tertiary'))
            }
            .alignItems(HorizontalAlign.Start)
            .layoutWeight(1)

            Text(this.container.session.token === undefined ? $r('app.string.status_guest') : $r('app.string.status_logged_in'))
              .fontSize(13)
              .fontColor(this.container.session.token === undefined ? $r('app.color.text_tertiary') : $r('app.color.success'))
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
