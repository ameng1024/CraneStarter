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
    </LegalPage>
  );
}
