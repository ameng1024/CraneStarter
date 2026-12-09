import type { Metadata } from "next";
import { Suspense } from "react";

import LoginForm from "./login-form";

export const metadata: Metadata = {
  title: "登录 · CraneStarter",
  description: "登录 CraneStarter 账号，查看账户资料与产品权益。",
};

export default function LoginPage() {
  return (
    <Suspense fallback={<div className="auth-card" />}>
      <LoginForm />
    </Suspense>
  );
}
