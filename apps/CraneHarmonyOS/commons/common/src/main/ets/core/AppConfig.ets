/**
 * 全局配置：克隆模板后优先修改这里。
 * 构建变体可通过 entry/build-profile.json5 的 buildOption 覆盖。
 */
export class AppConfig {
  static readonly appName: string = 'CraneStarter';
  static readonly bundleName: string = 'com.aurvis.crane';
  static readonly versionName: string = '1.0';
  static readonly versionCode: number = 1;
  static readonly apiBaseUrl: string = 'https://crane.aurvis.com.cn/admin';
  static readonly environment: string = 'debug';
  static readonly pageSize: number = 20;
  /** 帮助页与反馈页展示的联系邮箱，换成产品自己的邮箱即可。 */
  static readonly supportEmail: string = 'support@aurvis.com.cn';

  /** 官网域名：合规文件、官网入口与备案查询都从这里拼，换域名只改这一处。 */
  static readonly webBaseUrl: string = 'https://crane.aurvis.com.cn';

  /** 备案号占位。正式号码下来只改这两个常量，展示文案与查询链接一起生效。 */
  static readonly icpCode: string = 'XXXXXXXX';
  static readonly policeCode: string = 'XXXXXXXXXX';
}
