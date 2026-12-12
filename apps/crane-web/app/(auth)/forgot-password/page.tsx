import type { Metadata } from "next";

import ResetForm from "./reset-form";

export const metadata: Metadata = {
  title: "找回密码 · CraneStarter",
  description: "通过账号绑定的邮箱重置 CraneStarter 密码。",
};

export default function ForgotPasswordPage() {
  return <ResetForm />;
}
