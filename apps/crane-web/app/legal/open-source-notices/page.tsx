import type { Metadata } from "next";
import { getLegalDocument } from "../documents";
import { LegalBody } from "../legal-body";
import { LegalPage, legalMetadata } from "../legal-page";

const document = getLegalDocument("open-source-notices");

export const metadata: Metadata = legalMetadata(document);

export default function OpenSourceNoticesPage() {
  return (
    <LegalPage title={document.title} en={document.en}>
      <LegalBody slug={document.slug} />
      <a href="/licenses/lucide.txt" className="return-link" target="_blank" rel="noreferrer">
        查看 Lucide 图标许可原文
      </a>
    </LegalPage>
  );
}
