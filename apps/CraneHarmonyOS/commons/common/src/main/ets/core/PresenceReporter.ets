import { util } from '@kit.ArkTS';
import { deviceInfo } from '@kit.BasicServicesKit';
import { AppConfig } from './AppConfig';
import { AppLog } from './AppLog';
import { HttpClient } from './HttpClient';
import { PreferencesStore } from './PreferencesStore';
import { SessionStore } from './SessionStore';

interface HeartbeatPayload {
  device_id: string;
  platform: string;
  app_version: string;
  os_version: string;
  channel: string;
}

interface OfflinePayload {
  device_id: string;
}

/**
 * 在线状态上报：前台每 30s 一次心跳，切后台停止，退出登录主动下线。
 *
 * 服务端 TTL 90s，进程被杀或断网都不会留假在线，所以不需要断线检测；
 * 单次失败只记日志，下一个周期自动重试。未登录时整段跳过。
 */
export class PresenceReporter {
  private static readonly DEVICE_KEY: string = 'presence_device_id';
  private static readonly INTERVAL_MS: number = 30000;

  private readonly api: HttpClient;
  private readonly store: PreferencesStore;
  private readonly session: SessionStore;
  private deviceId: string = '';
  private timer: number = -1;

  constructor(api: HttpClient, store: PreferencesStore, session: SessionStore) {
    this.api = api;
    this.store = store;
    this.session = session;
  }

  /** 读取或生成设备 ID。首次启动生成一次，卸载重装才会变。 */
  async init(): Promise<void> {
    const saved = await this.store.getString(PresenceReporter.DEVICE_KEY, '');
    if (saved.length > 0) {
      this.deviceId = saved;
      return;
    }
    const generated = util.generateRandomUUID();
    this.deviceId = generated;
    await this.store.putString(PresenceReporter.DEVICE_KEY, generated);
  }

  /** 前台启动：立即上报一次，之后按间隔循环。重复调用不会叠定时器。 */
  start(): void {
    if (this.timer !== -1) {
      return;
    }
    void this.beat();
    this.timer = setInterval(() => {
      void this.beat();
    }, PresenceReporter.INTERVAL_MS);
  }

  /** 切后台时停掉循环，服务端 90s 后自然判离线。 */
  stop(): void {
    if (this.timer === -1) {
      return;
    }
    clearInterval(this.timer);
    this.timer = -1;
  }

  async beat(): Promise<void> {
    if (!this.session.isLoggedIn) {
      return;
    }
    const payload: HeartbeatPayload = {
      device_id: this.deviceId,
      platform: 'harmony',
      app_version: AppConfig.versionName,
      os_version: deviceInfo.osFullName,
      channel: AppConfig.environment
    };
    try {
      await this.api.post<object>('/api/v1/presence/heartbeat', payload);
    } catch (error) {
      AppLog.debug(`presence heartbeat skipped: ${(error as Error).message}`);
    }
  }

  /** 退出登录前调用：让后台立刻把本设备标为离线。失败不阻塞退出。 */
  async offline(): Promise<void> {
    if (!this.session.isLoggedIn) {
      return;
    }
    const payload: OfflinePayload = { device_id: this.deviceId };
    try {
      await this.api.post<object>('/api/v1/presence/offline', payload);
    } catch (error) {
      AppLog.debug(`presence offline skipped: ${(error as Error).message}`);
    }
  }
}
