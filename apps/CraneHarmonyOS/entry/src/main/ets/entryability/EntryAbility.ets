import { AbilityConstant, UIAbility, Want } from '@kit.AbilityKit';
import { window } from '@kit.ArkUI';
import { AppContainer, AppLog, GlobalContext, PreferencesStore } from 'common';

export default class EntryAbility extends UIAbility {
  private bootstrapTask: Promise<void> = Promise.resolve();

  onCreate(want: Want, launchParam: AbilityConstant.LaunchParam): void {
    GlobalContext.init(this.context);
    this.bootstrapTask = this.bootstrap();
  }

  private async bootstrap(): Promise<void> {
    const store = await PreferencesStore.create();
    await AppContainer.bootstrap(store);
    AppLog.info('CraneStarter started');
  }

  onWindowStageCreate(windowStage: window.WindowStage): void {
    this.bootstrapTask
      .then(() => {
        windowStage.loadContent('pages/Index', (error) => {
          if (error.code) {
            AppLog.error(`加载首页失败: ${error.message}`);
          }
        });
      })
      .catch((error: Error) => {
        AppLog.error(`初始化失败: ${error.message}`);
      });
  }

  onWindowStageDestroy(): void {
    AppLog.info('window stage destroyed');
  }

  onForeground(): void {
    AppLog.debug('foreground');
  }

  onBackground(): void {
    AppLog.debug('background');
  }

  onDestroy(): void {
    AppLog.info('ability destroyed');
  }
}
