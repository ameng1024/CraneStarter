import type { Metadata } from "next";
import { getLegalDocument } from "../documents";
import { LegalBody } from "../legal-body";
import { LegalPage, legalMetadata } from "../legal-page";

const document = getLegalDocument("member-agreement");

export const metadata: Metadata = legalMetadata(document);

export default function MemberAgreementPage() {
  return (
    <LegalPage title={document.title} en={document.en}>
      <LegalBody slug={document.slug} />
    </LegalPage>
  );
}
