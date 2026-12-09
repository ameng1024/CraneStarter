import Image from "next/image";
import Link from "next/link";
import type { Metadata } from "next";
import type { ReactNode } from "react";
import type { LegalDocument } from "./documents";

export function legalMetadata(document: LegalDocument): Metadata {
  return {
    title: `${document.title} · CraneStarter`,
    description: `CraneStarter 合规文件：${document.title}（${document.en}）。`,
  };
}

export function LegalPage({
  title,
  en,
  children,
}: {
  title: string;
  en: string;
  children?: ReactNode;
}) {
  return (
    <div className="legal">
      <header className="legal-header">
        <div className="shell legal-nav">
          <Link className="brand" href="/">
            <span className="brand-mark">
              <Image src="/crane-logo.jpg" alt="" width={34} height={34} />
            </span>
            <span className="brand-name">CraneStarter</span>
          </Link>
          <span className="legal-nav-meta">Legal</span>
        </div>
      </header>

      <main className="legal-main">
        <article className="shell legal-doc">
          <p className="legal-kicker">合规文件</p>
          <h1>{title}</h1>
          <p className="legal-en">{en}</p>
          <div className="legal-body">{children}</div>
        </article>
      </main>

      <footer className="legal-footer">
        <div className="shell legal-footer-inner">
          <span>© 2026 CraneStarter</span>
          <span>crane.aurvis.com.cn</span>
        </div>
      </footer>
    </div>
  );
}
