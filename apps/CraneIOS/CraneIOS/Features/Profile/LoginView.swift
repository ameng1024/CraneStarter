import SwiftUI

struct LoginView: View {
    @Environment(AppContainer.self) private var container
    @Environment(\.dismiss) private var dismiss
    @State private var submitting = false
    @State private var agreed = false

    var body: some View {
        GeometryReader { geometry in
            ScrollView {
                VStack(spacing: 0) {
                    Spacer(minLength: 32)
                    VStack(spacing: 8) {
                        BrandMarkAvatar(size: 112, showsBorder: true)
                            .accessibilityHidden(true)
                            .padding(.bottom, 12)
                        Text("CraneStarter").font(.largeTitle.bold())
                        Text(L("原生多端 App 工程模板"))
                            .font(.subheadline)
                            .foregroundStyle(.secondary)
                    }
                    .multilineTextAlignment(.center)
                    Spacer(minLength: 48)
                    SocialLoginView(agreed: agreed, submitting: $submitting)
                    AuthAgreementRow(isAgreed: $agreed, alignment: .center)
                        .disabled(submitting)
                        .padding(.top, 20)
                }
                .frame(maxWidth: 410)
                .frame(minHeight: max(0, geometry.size.height - 20))
                .padding(.horizontal, 24)
                .padding(.bottom, 20)
                .frame(maxWidth: .infinity)
            }
        }
        .background(Color(uiColor: .systemBackground))
        .navigationBarTitleDisplayMode(.inline)
        .toolbar(.hidden, for: .tabBar)
        .onAppear {
            if container.session.isSignedIn { dismiss() }
        }
        .onChange(of: container.session.isSignedIn) { _, signedIn in
            if signedIn { dismiss() }
        }
    }
}
