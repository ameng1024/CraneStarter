import type { Metadata } from "next";

import ResetForm from "./reset-form";

export const metadata: Metadata = {
  title: "找回密码 · CraneStarter",
  description: "通过注册邮箱验证码重置 CraneStarter 账号密码。",
};

export default function ForgotPasswordPage() {
  return <ResetForm />;
}
