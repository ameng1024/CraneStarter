import type { Metadata } from "next";
import { Suspense } from "react";

import LoginForm from "./login-form";

export const metadata: Metadata = {
  title: "登录 · CraneStarter",
  description: "用用户名、手机号或邮箱登录 CraneStarter，查看个人资料与登录状态。",
};

export default function LoginPage() {
  return (
    <Suspense fallback={<div className="auth-card" />}>
      <LoginForm />
    </Suspense>
  );
}
