import Image from "next/image";
import Link from "next/link";

export const repository = "https://github.com/ameng1024/CraneStarter";

export function Brand() {
    return (
        <Link className="brand" href="/" aria-label="CraneStarter 首页">
            <Image src="/crane-logo.jpg" width={42} height={42} alt="" loading="eager" />
            CraneStarter
        </Link>
    );
}

export function PageHeader({ legal = false }: { legal?: boolean }) {
    return (
        <header className="page-header">
            <div className="shell page-nav">
                <Brand />
                <Link className="return-link" href={legal ? "/legal" : "/"}>
                    {legal ? "全部合规文件" : "返回首页"}
                </Link>
            </div>
        </header>
    );
}

export function AccountFooter() {
    return (
        <footer className="auth-footer">
            <div className="shell auth-footer-inner">
                <span>CraneStarter · 原生多端 App 工程模板</span>
                <span className="auth-footer-links">
                    <Link href="/legal/user-agreement">用户协议</Link>
                    <Link href="/legal/privacy-policy">隐私政策</Link>
                </span>
            </div>
        </footer>
    );
}
