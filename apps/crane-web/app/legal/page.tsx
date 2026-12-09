import Link from "next/link";
import type { Metadata } from "next";
import { legalDocuments } from "./documents";
import { LegalPage } from "./legal-page";

export const metadata: Metadata = {
  title: "合规清单 · CraneStarter",
  description: "CraneStarter 合规文件索引：协议、资质与个人信息清单。",
};

export default function LegalIndexPage() {
  return (
    <LegalPage title="合规清单" en="Compliance">
      <ul className="legal-index">
        {legalDocuments.map((document, index) => (
          <li key={document.slug}>
            <Link href={`/legal/${document.slug}`}>
              <span className="legal-index-no">{String(index + 1).padStart(2, "0")}</span>
              <span className="legal-index-title">{document.title}</span>
              <span className="legal-index-en">{document.en}</span>
              <span className="legal-index-arrow" aria-hidden="true">
                →
              </span>
            </Link>
          </li>
        ))}
      </ul>
    </LegalPage>
  );
}
