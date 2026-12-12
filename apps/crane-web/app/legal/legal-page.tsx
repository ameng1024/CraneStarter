import { PageHeader } from "../site";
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
  index = false,
}: {
  title: string;
  en: string;
  children: ReactNode;
  index?: boolean;
}) {
  return (
    <div className="legal" id="reader">
      <PageHeader legal={!index} />

      <main className="legal-main">
        <article className="shell legal-doc">
          <p className="legal-kicker">{index ? "CraneStarter" : "合规文件"}</p>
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
