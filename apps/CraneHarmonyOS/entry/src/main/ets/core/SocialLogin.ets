import { bundleManager, common, Want } from '@kit.AbilityKit';
import { util } from '@kit.ArkTS';
import { BaseReq, BaseResp, SendAuthReq, SendAuthResp, WXApi, WXAPIFactory, WXApiEventHandler } from '@tencent/wechat_open_sdk';
import { AuthReqOptions, AuthResultType, IQQOpenApi, QQOpenApiFactory } from '@tencent/qq-open-sdk';
import { AuthSession } from 'common';

export interface SocialRequest {
  provider: string;
  code?: string;
  access_token?: string;
  open_id?: string;
}

export interface SocialResult extends AuthSession {
  bind_required: boolean;
  ticket?: string;
}

type Complete = (request?: SocialRequest, reason?: Resource) => void;

class WeChatCallback implements WXApiEventHandler {
  onReq(req: BaseReq): void {}
  onResp(resp: BaseResp): void {
    if (resp instanceof SendAuthResp) {
      SocialLogin.received(resp);
    }
  }
}

// 平台公开标识统一来自 entry 模块，QQ 的回调 host 必须和 qq_app_id 一致。
export class SocialLogin {
  private static appId(key: string): string {
    try {
      const flags = bundleManager.BundleFlag.GET_BUNDLE_INFO_WITH_HAP_MODULE |
        bundleManager.BundleFlag.GET_BUNDLE_INFO_WITH_METADATA;
      const entry = bundleManager.getBundleInfoForSelfSync(flags).hapModulesInfo.find(item => item.name === 'entry');
      return entry?.metadata.find(item => item.name === key)?.value?.trim() ?? '';
    } catch {
      return '';
    }
  }

  static readonly huaweiConfigured: boolean = SocialLogin.appId('client_id').length > 0;
  private static readonly wechatId: string = SocialLogin.appId('wechat_app_id');
  private static readonly qqId: number = Number(SocialLogin.appId('qq_app_id'));
  private static wx?: WXApi;
  private static qq?: IQQOpenApi;
  private static state: string = '';
  private static pending?: Complete;
  private static timer: number = -1;

  static handleWant(want: Want): void {
    if (!SocialLogin.pending) {
      return;
    }
    try {
      if (SocialLogin.state) {
        SocialLogin.wx?.handleWant(want, new WeChatCallback());
      } else if (want.uri?.startsWith('qqopenapi://' + SocialLogin.qqId + '/auth')) {
        SocialLogin.qq?.handleResult(want);
      }
    } catch {
      SocialLogin.finish(undefined, $r('app.string.oauth_failed'));
    }
  }

  static received(resp: SendAuthResp): void {
    if (!SocialLogin.state || resp.state !== SocialLogin.state) {
      return;
    }
    if (resp.errCode === 0 && resp.code) {
      SocialLogin.finish({ provider: 'wechat', code: resp.code });
    } else {
      SocialLogin.finish(undefined, resp.errCode === -2 ? undefined : $r('app.string.oauth_failed'));
    }
  }

  static cancel(): void {
    clearTimeout(SocialLogin.timer);
    SocialLogin.pending = undefined;
    SocialLogin.state = '';
    SocialLogin.qq = undefined;
    SocialLogin.wx = undefined;
  }

  private static finish(request?: SocialRequest, reason?: Resource): void {
    const callback = SocialLogin.pending;
    SocialLogin.cancel();
    callback?.(request, reason);
  }

  static async start(provider: string, context: common.UIAbilityContext, done: Complete): Promise<void> {
    if (SocialLogin.pending) {
      return;
    }
    SocialLogin.pending = done;
    SocialLogin.timer = setTimeout(() => SocialLogin.finish(undefined, $r('app.string.oauth_failed')), 120000);
    try {
      if (provider === 'wechat') {
        if (!SocialLogin.wechatId) {
          SocialLogin.finish(undefined, $r('app.string.oauth_config'));
          return;
        }
        const api = WXAPIFactory.createWXAPI(SocialLogin.wechatId, context);
        SocialLogin.wx = api;
        if (!api.isWXAppInstalled()) {
          SocialLogin.finish(undefined, $r('app.string.oauth_install'));
          return;
        }
        const req = new SendAuthReq();
        req.scope = 'snsapi_userinfo';
        SocialLogin.state = util.generateRandomUUID();
        req.state = SocialLogin.state;
        const sent = await api.sendReq(context, req);
        if (!sent && SocialLogin.pending === done) {
          SocialLogin.finish(undefined, $r('app.string.oauth_failed'));
        }
        return;
      }
      if (!SocialLogin.qqId) {
        SocialLogin.finish(undefined, $r('app.string.oauth_config'));
        return;
      }
      const api = QQOpenApiFactory.createApi(SocialLogin.qqId);
      SocialLogin.qq = api;
      if (!api.isQQInstalled()) {
        SocialLogin.finish(undefined, $r('app.string.oauth_install'));
        return;
      }
      const options = new AuthReqOptions();
      options.scope = 'get_user_info';
      const result = await api.login(options);
      if (SocialLogin.pending !== done) {
        return;
      }
      const auth = result.authResponse;
      if (result.type === AuthResultType.Success && auth?.authCode && auth.openId) {
        SocialLogin.finish({ provider: 'qq', access_token: auth.authCode, open_id: auth.openId });
      } else {
        SocialLogin.finish(undefined, result.type === AuthResultType.Cancel ? undefined : $r('app.string.oauth_failed'));
      }
    } catch {
      if (SocialLogin.pending === done) {
        SocialLogin.finish(undefined, $r('app.string.oauth_failed'));
      }
    }
  }
}
