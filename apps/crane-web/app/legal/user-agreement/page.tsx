import type { Metadata } from "next";
import { getLegalDocument } from "../documents";
import { LegalBody } from "../legal-body";
import { LegalPage, legalMetadata } from "../legal-page";

const document = getLegalDocument("user-agreement");

export const metadata: Metadata = legalMetadata(document);

export default function UserAgreementPage() {
  return (
    <LegalPage title={document.title} en={document.en}>
      <LegalBody slug={document.slug} />
    </LegalPage>
  );
}
