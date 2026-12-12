//
//  WebLinks.swift
//  CraneStarter
//

import SwiftUI
import UIKit

/// 官网上的合规文件。slug 与 `apps/crane-web/app/legal/documents.ts` 一一对应，
/// 两边任一处增删文档时另一处要同步改，否则会跳到 404。
struct LegalDocument: Identifiable, Hashable, Sendable {
    let slug: String
    let title: String
    let symbol: String
    let tint: Color

    var id: String { slug }
}

/// 官网、合规文件与备案查询的地址集中在这里，换域名只改 [baseURL]。
enum WebLinks {
    static let baseURL = "https://crane.aurvis.com.cn"

    static var website: URL {
        URL(string: baseURL + "/") ?? URL(string: "https://crane.aurvis.com.cn")!
    }

    /// 注册、找回密码只在官网提供，原生端不开页面。
    static var registerURL: URL {
        URL(string: baseURL + "/register") ?? URL(string: "https://crane.aurvis.com.cn/register")!
    }

    static var forgotPasswordURL: URL {
        URL(string: baseURL + "/forgot-password") ?? URL(string: "https://crane.aurvis.com.cn/forgot-password")!
    }

    /// 每次读取都重新取文案，App 内切换语言后立刻生效。
    static var legalDocuments: [LegalDocument] {
        [
            LegalDocument(
                slug: "user-agreement",
                title: L("用户协议"),
                symbol: "square.and.pencil",
                tint: AppColor.secondary
            ),
            LegalDocument(
                slug: "privacy-policy",
                title: L("隐私政策"),
                symbol: "lock.fill",
                tint: AppColor.success
            ),
            LegalDocument(
                slug: "member-agreement",
                title: L("会员服务协议"),
                symbol: "star.fill",
                tint: AppColor.warning
            ),
            LegalDocument(
                slug: "collected-personal-info",
                title: L("已收集个人信息清单"),
                symbol: "person.fill",
                tint: AppColor.secondary
            ),
            LegalDocument(
                slug: "third-party-sharing",
                title: L("第三方信息共享清单"),
                symbol: "square.and.arrow.up",
                tint: AppColor.warning
            ),
            LegalDocument(
                slug: "app-permissions",
                title: L("应用权限说明"),
                symbol: "gearshape.fill",
                tint: AppColor.success
            ),
            LegalDocument(
                slug: "open-source-notices",
                title: L("开源软件声明"),
                symbol: "wrench.and.screwdriver.fill",
                tint: AppColor.secondary
            ),
        ]
    }

    /// 统一走 UIApplication 打开外链；回调告诉调用方有没有成功，失败时页面可以提示。
    static func open(_ url: URL, completion: @escaping (Bool) -> Void = { _ in }) {
        UIApplication.shared.open(url, options: [:], completionHandler: completion)
    }

    static func legalURL(_ document: LegalDocument) -> URL? {
        URL(string: "/legal/\(document.slug)", relativeTo: URL(string: baseURL))
    }

    /// 工信部 ICP 备案查询。
    static var icpQuery: URL? {
        URL(string: "https://beian.miit.gov.cn/")
    }

    /// 公安联网备案查询，链接里的 code 跟着备案号走。
    static var policeQuery: URL? {
        URL(string: "https://beian.mps.gov.cn/#/query/webSearch?code=\(AppConfig.current.policeCode)")
    }

    /// App Store 评分页。未填 StoreAppID 时返回 nil，由界面提示「尚未上架」。
    static var storeReview: URL? {
        let appID = AppConfig.current.appStoreID
        guard !appID.isEmpty else { return nil }
        return URL(string: "https://apps.apple.com/cn/app/id\(appID)?action=write-review")
    }
}
