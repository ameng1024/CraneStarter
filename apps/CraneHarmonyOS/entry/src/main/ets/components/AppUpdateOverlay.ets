import { common } from '@kit.AbilityKit';
import { BusinessError } from '@kit.BasicServicesKit';

/**
 * 应用级更新提示：盖住整页、拦截底层点击。
 * 可选更新能「稍后再说」，强制更新只留「立即更新」，点遮罩或返回都不会关闭。
 */
@ComponentV2
export struct AppUpdateOverlay {
  @Param forceUpdate: boolean = false;
  @Param currentVersion: string = '';
  @Param latestVersion: string = '';
  @Param releaseNote: string = '';
  @Param downloadUrl: string = '';
  @Event onDismiss: () => void = () => {
  };

  private openDownload(): void {
    if (this.downloadUrl.length === 0) {
      this.showToast($r('app.string.update_no_download_url'));
      return;
    }
    const context = this.getUIContext().getHostContext();
    if (context === undefined) {
      this.showToast($r('app.string.about_link_failed'));
      return;
    }
    (context as common.UIAbilityContext).startAbility({
      action: 'ohos.want.action.viewData',
      uri: this.downloadUrl
    }).then(() => {
      // 可选更新点完收起；强制更新保留弹层，从浏览器回来仍能看到入口。
      if (!this.forceUpdate) {
        this.onDismiss();
      }
    }).catch((error: BusinessError) => {
      this.showToast($r('app.string.about_link_failed'));
    });
  }

  private showToast(message: ResourceStr): void {
    this.getUIContext().getPromptAction().showToast({ message: message, duration: 2000 });
  }

  @Builder
  dialogButton(title: ResourceStr, primary: boolean, action: () => void) {
    Text(title)
      .layoutWeight(1)
      .fontSize(16)
      .fontWeight(primary ? FontWeight.Medium : FontWeight.Normal)
      .fontColor(primary ? $r('app.color.on_accent') : $r('app.color.text_primary'))
      .textAlign(TextAlign.Center)
      .padding({ top: 13, bottom: 13 })
      .backgroundColor(primary ? $r('app.color.accent') : $r('app.color.surface_muted'))
      .borderRadius(14)
      .onClick(action)
  }

  build() {
    Stack({ alignContent: Alignment.Center }) {
      Column()
        .width('100%')
        .height('100%')
        .backgroundColor('#66000000')
        .onClick(() => {
          if (!this.forceUpdate) {
            this.onDismiss();
          }
        })

      Column({ space: 12 }) {
        Text(this.forceUpdate ? $r('app.string.update_force_title') : $r('app.string.update_title'))
          .width('100%')
          .fontSize(22)
          .fontWeight(FontWeight.Medium)
          .fontColor($r('app.color.text_primary'))

        Text($r('app.string.update_version_line', this.currentVersion, this.latestVersion))
          .width('100%')
          .fontSize(15)
          .fontColor($r('app.color.text_primary'))

        if (this.forceUpdate) {
          Text($r('app.string.update_force_message'))
            .width('100%')
            .fontSize(14)
            .fontColor($r('app.color.warning'))
            .lineHeight(21)
        }

        if (this.releaseNote.length > 0) {
          Text(this.releaseNote)
            .width('100%')
            .fontSize(13)
            .fontColor($r('app.color.text_secondary'))
            .lineHeight(20)
        }

        Row({ space: 12 }) {
          if (!this.forceUpdate) {
            this.dialogButton($r('app.string.update_later'), false, () => {
              this.onDismiss();
            })
          }
          this.dialogButton($r('app.string.update_now'), true, () => {
            this.openDownload();
          })
        }
        .width('100%')
        .margin({ top: 8 })
      }
      .width('86%')
      .constraintSize({ maxWidth: 420 })
      .padding(22)
      .alignItems(HorizontalAlign.Start)
      .backgroundColor($r('app.color.surface'))
      .borderRadius(22)
      .border({ width: 1, color: $r('app.color.divider') })
    }
    .width('100%')
    .height('100%')
  }
}
