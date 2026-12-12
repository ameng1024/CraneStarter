//
//  CapabilitiesView.swift
//  CraneStarter
//

import SwiftUI

/// 能力页的二级跳转目标。值类型路由，参数跟着枚举走。
enum CapabilityRoute: Hashable {
    case network
    case paging
    case database
    case storage
    case cache
    case navArgs(source: String, step: Int)
    case navResult
    case login
    case member
    case screenAdapt
}

/// 能力页：一个页面、一套导航，分核心、导航、拓展三章。
/// 每个条目都能点进一个可运行的示例页，示例页的返回与结果回传都走同一套路由。
struct CapabilitiesView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dynamicTypeSize) private var dynamicTypeSize

    @State private var lastResult: String?
    @State private var cacheSize: Int64 = 0
    @State private var showsClearedAlert = false

    var body: some View {
        NavigationStack {
            ScrollView {
                VStack(alignment: .leading, spacing: AppMetrics.sectionSpacing) {
                    header
                    coreSection
                    navigationSection
                    extensionSection
                }
                .padding(.horizontal, AppMetrics.screenPadding)
                .padding(.top, 4)
                .padding(.bottom, 110)
            }
            .scrollIndicators(.hidden)
            .background(BrandBackground())
            .navigationTitle(L("能力"))
            .navigationBarTitleDisplayMode(.large)
            .navigationDestination(for: CapabilityRoute.self) { route in
                // 推入二级页时保留底部标签栏，符合 iOS 的导航习惯。
                destination(for: route)
            }
            .task { await refreshCacheSize() }
            .alert(L("缓存已清除"), isPresented: $showsClearedAlert) {
                Button(L("好"), role: .cancel) {}
            }
        }
    }

    private var header: some View {
        Group {
            if dynamicTypeSize.isAccessibilitySize {
                VStack(alignment: .leading, spacing: 10) {
                    BrandMarkAvatar(size: 42)
                    headerText
                    headerPill
                }
                .frame(maxWidth: .infinity, alignment: .leading)
            } else {
                HStack(spacing: 12) {
                    BrandMarkAvatar(size: 42)
                    headerText
                    Spacer(minLength: 8)
                    headerPill
                }
            }
        }
    }

    private var headerText: some View {
        Text(L("核心、导航、拓展三章合一"))
            .font(AppFont.callout())
            .foregroundStyle(AppColor.textSecondary)
    }

    private var headerPill: some View {
        StatusPill(
            title: container.config.environment.title,
            tint: AppColor.success
        )
    }

    private var coreSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: L("核心"))

            CraneCard {
                VStack(spacing: 13) {
                    InfoRow(title: L("版本"), value: container.config.versionDescription)
                    Divider().overlay(AppColor.separator)
                    InfoRow(
                        title: "Bundle ID",
                        value: container.config.bundleIdentifier,
                        isMonospaced: true
                    )
                    Divider().overlay(AppColor.separator)
                    InfoRow(
                        title: L("API 地址"),
                        value: container.config.apiHostDescription,
                        isMonospaced: true
                    )
                    Divider().overlay(AppColor.separator)
                    InfoRow(
                        title: L("缓存"),
                        value: ByteCountFormatter.string(fromByteCount: cacheSize, countStyle: .file)
                    )
                }
            }

            DemoRowsCard {
                DemoRowLink(
                    route: .network,
                    icon: "arrow.triangle.2.circlepath",
                    title: L("网络与状态"),
                    subtitle: L("加载、空、错误、成功四态"),
                    tint: AppColor.secondary
                )
                rowDivider
                DemoRowLink(
                    route: .paging,
                    icon: "list.bullet.rectangle",
                    title: L("分页列表"),
                    subtitle: L("滚动加载、失败重试、到底提示"),
                    tint: AppColor.accent
                )
                rowDivider
                DemoRowLink(
                    route: .storage,
                    icon: "externaldrive",
                    title: L("本地存储"),
                    subtitle: L("Keychain 登录态与本地偏好"),
                    tint: AppColor.warning
                )
                rowDivider
                DemoRowLink(
                    route: .database,
                    icon: "cylinder.split.1x2",
                    title: L("本地数据库"),
                    subtitle: L("增删查与自动刷新"),
                    tint: AppColor.accent
                )
                rowDivider
                DemoRowLink(
                    route: .cache,
                    icon: "folder",
                    title: L("文件缓存"),
                    subtitle: L("写入、读取与清理"),
                    tint: AppColor.success
                )
            }
        }
    }

    private var navigationSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: L("导航"))

            DemoRowsCard {
                DemoRowLink(
                    route: .navArgs(source: L("能力页"), step: 1),
                    icon: "arrow.forward",
                    title: L("带参跳转"),
                    subtitle: L("值类型路由，参数跟着枚举走"),
                    tint: AppColor.accent
                )
                rowDivider
                DemoRowLink(
                    route: .navResult,
                    icon: "arrow.uturn.backward",
                    title: L("结果回传"),
                    subtitle: lastResult.map { L("最近结果：\($0)") }
                        ?? L("还没有回传结果"),
                    tint: AppColor.secondary
                )
                rowDivider
                // 未登录进登录页，已登录进会员页；这就是安卓端那层路由拦截的 iOS 版本。
                DemoRowLink(
                    route: container.session.isSignedIn ? .member : .login,
                    icon: "lock",
                    title: L("登录"),
                    subtitle: container.session.isSignedIn
                        ? L("已登录，可进会员页")
                        : L("未登录"),
                    tint: container.session.isSignedIn ? AppColor.success : AppColor.warning
                )
            }
        }
    }

    private var extensionSection: some View {
        VStack(alignment: .leading, spacing: 10) {
            SectionHeader(title: L("拓展"))

            // 拓展章第一行是屏幕适配示例，下面是和「我的 → 设置」共用的三张卡。
            DemoRowsCard {
                DemoRowLink(
                    route: .screenAdapt,
                    icon: "rectangle.split.3x1",
                    title: L("屏幕适配"),
                    subtitle: L("按窗口宽度切换四档断点"),
                    tint: AppColor.secondary
                )
            }

            // 主题、语言、清缓存三张卡和「我的 → 设置」共用一份实现。
            SettingsCards(
                settings: container.settings,
                cacheSize: cacheSize,
                onClearCache: clearCache
            )
        }
    }

    private var rowDivider: some View {
        Divider()
            .overlay(AppColor.separator)
            .padding(.leading, 62)
    }

    @ViewBuilder
    private func destination(for route: CapabilityRoute) -> some View {
        switch route {
        case .network:
            NetworkDemoView()
        case .paging:
            PagingDemoView()
        case .storage:
            StorageDemoView()
        case .database:
            NotesDemoView()
        case .cache:
            CacheDemoView()
        case let .navArgs(source, step):
            NavArgsDemoView(source: source, step: step)
        case .navResult:
            NavResultDemoView(selection: $lastResult)
        case .login:
            LoginView()
        case .member:
            MemberView()
        case .screenAdapt:
            ScreenAdaptDemoView()
        }
    }

    private func refreshCacheSize() async {
        cacheSize = await container.cache.sizeInBytes()
    }

    private func clearCache() {
        Task {
            await container.cache.clear()
            await refreshCacheSize()
            showsClearedAlert = true
        }
    }
}

/// 一列可点的示例条目，卡片内部自带分隔线。
struct DemoRowsCard<Content: View>: View {
    @ViewBuilder var content: Content

    var body: some View {
        CraneCard(padding: 0) {
            VStack(spacing: 0) {
                content
            }
            .padding(.vertical, 4)
        }
    }
}

struct DemoRowLink: View {
    let route: CapabilityRoute
    let icon: String
    let title: String
    let subtitle: String?
    var tint: Color = AppColor.secondary

    var body: some View {
        NavigationLink(value: route) {
            DemoRowBody(icon: icon, title: title, subtitle: subtitle, tint: tint)
        }
        .buttonStyle(.plain)
    }
}

/// 不带跳转的展示条目（例如结果回传、登录状态）。
struct DemoRowBody: View {
    let icon: String
    let title: String
    var subtitle: String?
    var tint: Color = AppColor.secondary

    var body: some View {
        HStack(spacing: 14) {
            SymbolTile(icon: icon, tint: tint)

            VStack(alignment: .leading, spacing: 1) {
                Text(title)
                    .font(AppFont.body(size: 15))
                    .foregroundStyle(AppColor.textPrimary)
                if let subtitle {
                    Text(subtitle)
                        .font(AppFont.caption())
                        .foregroundStyle(AppColor.textSecondary)
                        .lineLimit(1)
                }
            }

            Spacer(minLength: 8)

            Image(systemName: "chevron.right")
                .font(.system(size: 12, weight: .semibold))
                .foregroundStyle(AppColor.textTertiary)
        }
        .padding(.horizontal, AppMetrics.cardPadding)
        .padding(.vertical, 10)
        .contentShape(Rectangle())
    }
}

#Preview {
    CapabilitiesView()
        .environment(AppContainer())
}
