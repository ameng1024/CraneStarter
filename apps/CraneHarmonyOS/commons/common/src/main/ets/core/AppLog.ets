import { hilog } from '@kit.PerformanceAnalysisKit';

/**
 * 统一日志出口。发布前可按需把 level 调高，或在 LogDomain 中区分业务域。
 */
export class AppLog {
  private static readonly domain: number = 0x0001;
  private static readonly tag: string = 'CraneStarter';

  static debug(message: string): void {
    hilog.debug(AppLog.domain, AppLog.tag, '%{public}s', message);
  }

  static info(message: string): void {
    hilog.info(AppLog.domain, AppLog.tag, '%{public}s', message);
  }

  static warn(message: string): void {
    hilog.warn(AppLog.domain, AppLog.tag, '%{public}s', message);
  }

  static error(message: string): void {
    hilog.error(AppLog.domain, AppLog.tag, '%{public}s', message);
  }
}
