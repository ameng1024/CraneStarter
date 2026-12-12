import { AppConfig } from 'common';

/**
 * 官网上的合规文件。slug 与 `apps/crane-web/app/legal/documents.ts` 一一对应，
 * 两边任一处增删文档时另一处要同步改，否则会跳到 404。
 */
export class LegalDoc {
  readonly slug: string;
  readonly title: Resource;
  readonly symbol: Resource;
  readonly tint: Resource;

  constructor(slug: string, title: Resource, symbol: Resource, tint: Resource) {
    this.slug = slug;
    this.title = title;
    this.symbol = symbol;
    this.tint = tint;
  }
}

/** 图标只用工程里已经验过的系统符号，避免个别机型上取不到。 */
export const LEGAL_DOCS: LegalDoc[] = [
  new LegalDoc(
    'user-agreement',
    $r('app.string.legal_user_agreement'),
    $r('sys.symbol.doc_text'),
    $r('app.color.secondary')
  ),
  new LegalDoc(
    'privacy-policy',
    $r('app.string.legal_privacy_policy'),
    $r('sys.symbol.lock'),
    $r('app.color.success')
  ),
  new LegalDoc(
    'member-agreement',
    $r('app.string.legal_member_agreement'),
    $r('sys.symbol.checkmark_circle'),
    $r('app.color.warning')
  ),
  new LegalDoc(
    'collected-personal-info',
    $r('app.string.legal_collected_info'),
    $r('sys.symbol.list_bullet'),
    $r('app.color.secondary')
  ),
  new LegalDoc(
    'third-party-sharing',
    $r('app.string.legal_third_party'),
    $r('sys.symbol.person'),
    $r('app.color.warning')
  ),
  new LegalDoc(
    'app-permissions',
    $r('app.string.legal_permissions'),
    $r('sys.symbol.gearshape'),
    $r('app.color.success')
  ),
  new LegalDoc(
    'open-source-notices',
    $r('app.string.legal_open_source'),
    $r('sys.symbol.rectangle_stack'),
    $r('app.color.secondary')
  )
];

/** 官网、备案查询地址集中在这里。 */
export class WebLinks {
  static readonly website: string = `${AppConfig.webBaseUrl}/`;

  static readonly icpQuery: string = 'https://beian.miit.gov.cn/';

  /** 注册、找回密码只在官网做，原生端不开页面。 */
  static readonly registerUrl: string = `${AppConfig.webBaseUrl}/register`;

  static readonly forgotPasswordUrl: string = `${AppConfig.webBaseUrl}/forgot-password`;

  static legalUrl(slug: string): string {
    return `${AppConfig.webBaseUrl}/legal/${slug}`;
  }

  /** 公安备案查询，链接里的 code 跟着备案号走。 */
  static policeQuery(): string {
    return `https://beian.mps.gov.cn/#/query/webSearch?code=${AppConfig.policeCode}`;
  }

  /** 应用市场详情页。上架后同一入口直达评分/评论。 */
  static storeDetail(): string {
    return `appmarket://details?id=${AppConfig.bundleName}`;
  }
}
