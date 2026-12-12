import SwiftUI

/// 同一入口在「我的」及各子页面中共用图形和颜色。
enum ProfileIcon {
    case settings, help, feedback, about, theme, language, cache, update
    case rating, website, mail, device, reply
    case legal(String)

    var style: (symbol: String, color: Color) {
        switch self {
        case .settings: ("gearshape.fill", .blue)
        case .help: ("questionmark.circle.fill", .orange)
        case .feedback: ("square.and.pencil", .green)
        case .about: ("info.circle.fill", .purple)
        case .theme: ("circle.lefthalf.filled", .indigo)
        case .language: ("globe", .blue)
        case .cache: ("trash.fill", .orange)
        case .update: ("arrow.triangle.2.circlepath", .green)
        case .rating: ("star.fill", .orange)
        case .website: ("safari.fill", .blue)
        case .mail: ("envelope.fill", .blue)
        case .device: ("iphone", .blue)
        case .reply: ("bubble.left.and.bubble.right.fill", .green)
        case .legal(let slug):
            switch slug {
            case "privacy-policy": ("lock.fill", .green)
            case "member-agreement": ("star.fill", .orange)
            case "collected-personal-info": ("person.fill", .indigo)
            case "third-party-sharing": ("square.and.arrow.up", .teal)
            case "app-permissions": ("hand.raised.fill", .purple)
            case "open-source-notices": ("chevron.left.forwardslash.chevron.right", .gray)
            default: ("doc.text.fill", .blue)
            }
        }
    }
}

struct ProfileRow: View {
    let icon: ProfileIcon
    let title: String
    var subtitle: String? = nil

    var body: some View {
        let style = icon.style
        let tile = RoundedRectangle(cornerRadius: 10, style: .continuous)
        HStack(spacing: 14) {
            Image(systemName: style.symbol)
                .font(.system(size: 22, weight: .medium))
                .foregroundStyle(.white)
                .frame(width: 38, height: 38)
                .background(style.color.gradient, in: tile)
                .overlay(tile.strokeBorder(style.color.opacity(0.65), lineWidth: 1))
                .accessibilityHidden(true)
            VStack(alignment: .leading, spacing: 3) {
                Text(title).font(.body).foregroundStyle(Color.primary)
                if let subtitle {
                    Text(subtitle).font(.subheadline).foregroundStyle(Color.secondary)
                }
            }
            .alignmentGuide(.listRowSeparatorLeading) { $0[.leading] }
        }
        .frame(minHeight: 44)
        .multilineTextAlignment(.leading)
    }
}
