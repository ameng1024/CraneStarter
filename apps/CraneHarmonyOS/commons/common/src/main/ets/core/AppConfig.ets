/**
 * 全局配置：克隆模板后优先修改这里。
 * 构建变体可通过 entry/build-profile.json5 的 buildOption 覆盖。
 */
export class AppConfig {
  static readonly appName: string = 'CraneStarter';
  static readonly bundleName: string = 'com.aurvis.crane';
  static readonly versionName: string = '1.0.0';
  static readonly versionCode: number = 1000000;
  static readonly apiBaseUrl: string = 'https://api.example.com';
  static readonly environment: string = 'debug';
  static readonly pageSize: number = 20;
}
