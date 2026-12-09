import type { Metadata } from "next";

import RegisterForm from "./register-form";

export const metadata: Metadata = {
  title: "注册 · CraneStarter",
  description: "注册 CraneStarter 账号，创建后即可登录并使用全部能力。",
};

export default function RegisterPage() {
  return <RegisterForm />;
}
