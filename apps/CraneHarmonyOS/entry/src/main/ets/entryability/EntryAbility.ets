import { SocialLogin } from '../core/SocialLogin';
import { AbilityConstant, UIAbility, Want } from '@kit.AbilityKit';
import { window } from '@kit.ArkUI';
import { AppContainer, AppLog, GlobalContext, PreferencesStore } from 'common';

export default class EntryAbility extends UIAbility {
  private bootstrapTask: Promise<void> = Promise.resolve();

  onCreate(want: Want, launchParam: AbilityConstant.LaunchParam): void {
    GlobalContext.init(this.context);
    this.bootstrapTask = this.bootstrap();
  }

  onNewWant(want: Want, launchParam: AbilityConstant.LaunchParam): void {
    SocialLogin.handleWant(want);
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
            return;
          }
          // 首页起来时先补一次心跳：onForeground 可能早于容器初始化，那次会被跳过
          try {
            AppContainer.get().presence.start();
          } catch (startError) {
            AppLog.debug(`presence start skipped: ${(startError as Error).message}`);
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
    // 在线状态：前台立即心跳、之后每 30s 一次
    try {
      AppContainer.get().presence.start();
    } catch (error) {
      AppLog.debug(`presence start skipped: ${(error as Error).message}`);
    }
  }

  onBackground(): void {
    AppLog.debug('background');
    // 切后台停掉心跳，服务端 90s 后自然判离线
    try {
      AppContainer.get().presence.stop();
    } catch (error) {
      AppLog.debug(`presence stop skipped: ${(error as Error).message}`);
    }
  }

  onDestroy(): void {
    AppLog.info('ability destroyed');
  }
}
