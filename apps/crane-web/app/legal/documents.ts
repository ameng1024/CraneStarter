export type LegalDocument = {
  slug: string;
  title: string;
  en: string;
};

export const legalDocuments: LegalDocument[] = [
  { slug: "user-agreement", title: "用户协议", en: "User Agreement" },
  { slug: "privacy-policy", title: "隐私协议", en: "Privacy Policy" },
  { slug: "member-agreement", title: "会员服务协议", en: "Membership Agreement" },
  {
    slug: "collected-personal-info",
    title: "已收集个人信息清单",
    en: "Collected Personal Information",
  },
  {
    slug: "third-party-sharing",
    title: "第三方信息共享清单",
    en: "Third-Party Information Sharing",
  },
  { slug: "app-permissions", title: "应用权限说明", en: "App Permissions" },
  {
    slug: "open-source-notices",
    title: "开源软件声明",
    en: "Open Source Notices",
  },
];

export function getLegalDocument(slug: string): LegalDocument {
  const document = legalDocuments.find((item) => item.slug === slug);

  if (!document) {
    throw new Error(`Unknown legal document: ${slug}`);
  }

  return document;
}
