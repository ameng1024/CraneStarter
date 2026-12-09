import type { LegalContent } from "../types";
import { appPermissions } from "./app-permissions";
import { collectedPersonalInfo } from "./collected-personal-info";
import { memberAgreement } from "./member-agreement";
import { openSourceNotices } from "./open-source-notices";
import { privacyPolicy } from "./privacy-policy";
import { thirdPartySharing } from "./third-party-sharing";
import { userAgreement } from "./user-agreement";

export const legalContent: Record<string, LegalContent> = {
  "user-agreement": userAgreement,
  "privacy-policy": privacyPolicy,
  "member-agreement": memberAgreement,
  "collected-personal-info": collectedPersonalInfo,
  "third-party-sharing": thirdPartySharing,
  "app-permissions": appPermissions,
  "open-source-notices": openSourceNotices,
};

export function getLegalContent(slug: string): LegalContent | undefined {
  return legalContent[slug];
}
