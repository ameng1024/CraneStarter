import type { ReactNode } from "react";
import { AccountFooter, PageHeader } from "../site";

export default function AuthLayout({ children }: { children: ReactNode }) {
    return (
        <div className="auth-page">
            <PageHeader />
            <main className="shell auth-shell">
                <aside className="auth-aside">
                    <p className="eyebrow">CraneStarter ID</p>
                    <p className="auth-title">
                        一个账号，
                        <br />
                        登录官网与 App
                    </p>
                    <p className="auth-aside-lead">
                        使用同一账号登录 iOS、Android 和 HarmonyOS 客户端，查看个人资料和站内消息。
                    </p>
                </aside>
                <section className="auth-panel">{children}</section>
            </main>
            <AccountFooter />
        </div>
    );
}
