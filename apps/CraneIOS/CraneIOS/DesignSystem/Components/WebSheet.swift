//
//  WebSheet.swift
//  CraneStarter
//

import SwiftUI
import WebKit

/// 应用内网页弹层：协议、注册、找回密码都走这里，不依赖系统 Safari 跳转。
struct WebSheetItem: Identifiable {
    let id = UUID()
    let title: String
    let url: URL
}

struct WebSheet: View {
    let item: WebSheetItem

    @Environment(\.dismiss) private var dismiss

    var body: some View {
        NavigationStack {
            WebView(url: item.url)
                .ignoresSafeArea(edges: .bottom)
                .navigationTitle(item.title)
                .navigationBarTitleDisplayMode(.inline)
                .toolbar {
                    ToolbarItem(placement: .topBarTrailing) {
                        Button(L("关闭")) { dismiss() }
                    }
                }
        }
    }
}

private struct WebView: UIViewRepresentable {
    let url: URL

    func makeUIView(context: Context) -> WKWebView {
        let view = WKWebView()
        view.allowsBackForwardNavigationGestures = true
        view.load(URLRequest(url: url))
        return view
    }

    func updateUIView(_ uiView: WKWebView, context: Context) {}
}
