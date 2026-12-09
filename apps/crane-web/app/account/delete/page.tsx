import type { Metadata } from "next";

import DeleteAccountForm from "./delete-form";

export const metadata: Metadata = {
  title: "注销账号 · CraneStarter",
  description: "注销 CraneStarter 账号。此操作不可恢复。",
  robots: { index: false, follow: false },
};

export default function DeleteAccountPage() {
  return <DeleteAccountForm />;
}
