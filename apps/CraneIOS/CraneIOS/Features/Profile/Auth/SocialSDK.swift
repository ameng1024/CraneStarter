import Foundation
import TencentOpenAPI
import WechatOpenSDK

@MainActor
final class SocialSDK: NSObject, WXApiDelegate, TencentSessionDelegate {
    typealias Completion = ([String: String]?, String?) -> Void
    private var completion: Completion?
    private var state: String?
    private var provider: String?
    private var timeout: Task<Void, Never>?

    func start(_ channel: String, completion: @escaping Completion) {
        guard self.completion == nil else { return }
        let info = Bundle.main.infoDictionary
        let key = channel == "wechat" ? "WeChatAppID" : "QQAppID"
        guard let id = info?[key] as? String, !id.isEmpty,
              let host = info?["SocialLinkHost"] as? String, !host.isEmpty else {
            completion(nil, channel == "wechat" ? L("暂未配置微信登录") : L("暂未配置 QQ 登录"))
            return
        }
        self.completion = completion
        provider = channel
        let link = "https://\(host)/ios/\(channel)/"
        timeout = Task { [weak self] in
            try? await Task.sleep(for: .seconds(120))
            if !Task.isCancelled { self?.finish(nil, L("授权超时，请重试")) }
        }
        if channel == "wechat" {
            guard WXApi.registerApp(id, universalLink: link), WXApi.isWXAppInstalled() else {
                finish(nil, L("无法打开微信，请检查是否已安装")); return
            }
            let request = SendAuthReq()
            request.scope = "snsapi_userinfo"
            let nonce = UUID().uuidString
            state = nonce
            request.state = nonce
            WXApi.send(request) { @Sendable [weak self] ok in
                Task { @MainActor in
                    if !ok, self?.state == nonce { self?.finish(nil, L("授权失败，请重试")) }
                }
            }
        } else {
            TencentOAuth.setIsUserAgreedAuthorization(true)
            guard let sdk = TencentOAuth.sharedInstance() else {
                finish(nil, L("授权失败，请重试")); return
            }
            sdk.setupAppId(id, enableUniveralLink: true, universalLink: link, delegate: self)
            if !sdk.authorize(["get_user_info"]) { finish(nil, L("授权失败，请重试")) }
        }
    }

    func open(_ url: URL) {
        if provider == "wechat" { WXApi.handleOpen(url, delegate: self) }
        if provider == "qq" { TencentOAuth.handleOpen(url) }
    }

    func universal(_ activity: NSUserActivity) {
        if provider == "wechat" { WXApi.handleOpenUniversalLink(activity, delegate: self) }
        if provider == "qq", let url = activity.webpageURL { TencentOAuth.handleUniversalLink(url) }
    }

    func finish(_ data: [String: String]? = nil, _ error: String? = nil) {
        timeout?.cancel()
        let callback = completion
        completion = nil
        state = nil
        provider = nil
        callback?(data, error)
    }

    nonisolated func onResp(_ resp: BaseResp) {
        guard let auth = resp as? SendAuthResp else { return }
        let (nonce, code, status) = (auth.state, auth.code, auth.errCode)
        Task { @MainActor in
            guard provider == "wechat" else { return }
            if status == -2 { finish(); return }
            guard status == 0, nonce == state, let code, !code.isEmpty else {
                finish(nil, L("授权失败，请重试")); return
            }
            finish(["provider": "wechat", "code": code])
        }
    }

    nonisolated func onReq(_ req: BaseReq) {}
    nonisolated func tencentDidLogin() {
        Task { @MainActor in
            guard provider == "qq" else { return }
            guard let sdk = TencentOAuth.sharedInstance(),
                  let token = sdk.accessToken, !token.isEmpty,
                  let id = sdk.openId, !id.isEmpty else {
                finish(nil, L("授权失败，请重试")); return
            }
            finish(["provider": "qq", "access_token": token, "open_id": id])
        }
    }
    nonisolated func tencentDidNotLogin(_ cancelled: Bool) {
        Task { @MainActor in
            if provider == "qq" { finish(nil, cancelled ? nil : L("授权失败，请重试")) }
        }
    }
    nonisolated func tencentDidNotNetWork() { tencentDidNotLogin(false) }
}
