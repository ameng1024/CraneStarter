import { ApiError, HttpClient } from './HttpClient';
import { AppConfig } from './AppConfig';

/** `GET /api/v1/app/version/check` 的返回体，字段与后端 dto 对齐。 */
export interface AppUpdateCheck {
  platform: string;
  current_version: string;
  configured: boolean;
  enabled: boolean;
  force_update: boolean;
  has_update: boolean;
  min_version: string;
  latest_version: string;
  download_url: string;
  release_note: string;
}

/** 版本检查数据源，方便页面层替换成假实现。 */
export interface AppUpdateChecker {
  check(version: string): Promise<AppUpdateCheck>;
}

export class AppUpdateRepository implements AppUpdateChecker {
  private readonly api: HttpClient;

  constructor(api: HttpClient) {
    this.api = api;
  }

  check(version: string): Promise<AppUpdateCheck> {
    // 直接拼查询串：ArkTS 不允许匿名对象字面量，HttpClient 的 query 参数在这里用不上。
    const path = `/api/v1/app/version/check?platform=harmonyos&version=${encodeURIComponent(version)}`;
    return this.api.get<AppUpdateCheck>(path);
  }
}

/** 设置页手动检查的结果。 */
export enum ManualUpdateOutcome {
  NONE = 'none',
  UP_TO_DATE = 'upToDate',
  FAILED = 'failed'
}

/**
 * 版本策略的应用级状态：启动静默检查一次，设置页手动检查复用同一实例。
 * 弹不弹、是否强制由服务端算好，客户端不再自己比版本号。
 */
@ObservedV2
export class AppUpdateStore {
  private readonly checker: AppUpdateChecker;

  @Trace prompt: AppUpdateCheck | undefined = undefined;
  @Trace checking: boolean = false;
  /** 手动检查失败时的服务端文案；网络错误时为空，由页面用通用提示兜底。 */
  manualError: string = '';

  constructor(checker: AppUpdateChecker) {
    this.checker = checker;
  }

  get hasPrompt(): boolean {
    return this.prompt !== undefined;
  }

  get isForceUpdate(): boolean {
    return this.prompt !== undefined && this.prompt.force_update;
  }

  get promptCurrentVersion(): string {
    return this.prompt?.current_version ?? AppConfig.versionName;
  }

  get promptLatestVersion(): string {
    if (this.prompt === undefined) {
      return '';
    }
    return this.prompt.latest_version.length > 0 ? this.prompt.latest_version : this.prompt.min_version;
  }

  get promptReleaseNote(): string {
    return this.prompt?.release_note ?? '';
  }

  get promptDownloadUrl(): string {
    return this.prompt?.download_url ?? '';
  }

  async check(manual: boolean = false): Promise<ManualUpdateOutcome> {
    if (this.checking) {
      return ManualUpdateOutcome.NONE;
    }
    this.checking = true;
    this.manualError = '';
    try {
      const result = await this.checker.check(AppConfig.versionName);
      if (result.enabled && (result.force_update || result.has_update)) {
        this.prompt = result;
        return ManualUpdateOutcome.NONE;
      }
      // 策略关闭或已是最新时，清掉可能残留的旧提示。
      this.prompt = undefined;
      return manual ? ManualUpdateOutcome.UP_TO_DATE : ManualUpdateOutcome.NONE;
    } catch (error) {
      const apiError = error as ApiError;
      this.manualError = apiError.message.length > 0 ? apiError.message : '';
      return manual ? ManualUpdateOutcome.FAILED : ManualUpdateOutcome.NONE;
    } finally {
      this.checking = false;
    }
  }

  /** 强制更新时忽略关闭请求。 */
  dismissPrompt(): void {
    if (this.isForceUpdate) {
      return;
    }
    this.prompt = undefined;
  }
}
