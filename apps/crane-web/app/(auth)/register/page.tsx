import type { Metadata } from "next";

import RegisterForm from "./register-form";

export const metadata: Metadata = {
  title: "注册 · CraneStarter",
  description: "使用邮箱验证码注册 CraneStarter 个人账号。",
};

export default function RegisterPage() {
  return <RegisterForm />;
}
