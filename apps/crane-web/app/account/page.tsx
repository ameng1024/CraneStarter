import type { Metadata } from "next";

import AccountView from "./account-view";

export const metadata: Metadata = {
  title: "我的账号 · CraneStarter",
  description: "查看 CraneStarter 账号资料与登录状态。",
};

export default function AccountPage() {
  return <AccountView />;
}
