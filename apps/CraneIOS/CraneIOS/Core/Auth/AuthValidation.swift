//
//  AuthValidation.swift
//  CraneStarter
//

import Foundation

/// 表单校验，口径与后端 binding 保持一致：前端先拦一遍，服务端仍是最终裁决。
nonisolated enum AuthValidation {
    private static let emailPattern = #"^[^\s@]+@[^\s@]+\.[^\s@]+$"#
    private static let phonePattern = #"^1[3-9]\d{9}$"#

    /// 登录账号：带 `@` 按邮箱校验，否则按用户名。
    static func accountIssue(_ account: String) -> String? {
        let value = account.trimmingCharacters(in: .whitespacesAndNewlines)
        if value.isEmpty { return L("请填写账号或邮箱") }
        return value.contains("@") ? emailIssue(value) : usernameIssue(value)
    }

    static func usernameIssue(_ username: String) -> String? {
        let value = username.trimmingCharacters(in: .whitespacesAndNewlines)
        if value.isEmpty { return L("请填写用户名") }
        if value.count < 6 { return L("用户名至少 6 个字符") }
        if value.count > 20 { return L("用户名最长 20 个字符") }
        if value.contains(where: { $0.isWhitespace }) { return L("用户名不能包含空格") }
        return nil
    }

    static func emailIssue(_ email: String) -> String? {
        let value = email.trimmingCharacters(in: .whitespacesAndNewlines)
        if value.isEmpty { return L("请填写邮箱") }
        if value.count > 100 { return L("邮箱过长") }
        if value.range(of: emailPattern, options: .regularExpression) == nil {
            return L("邮箱格式不正确")
        }
        return nil
    }

    /// 登录只做长度下限，避免把历史账号拦在门外。
    static func loginPasswordIssue(_ password: String) -> String? {
        if password.isEmpty { return L("请填写密码") }
        if password.count < 6 { return L("密码至少 6 位") }
        return nil
    }

    /// 国内手机号：11 位、1 开头、第二位 3–9，与后端 `isPhone` 一致。
    static func phoneIssue(_ phone: String) -> String? {
        let value = phone.trimmingCharacters(in: .whitespacesAndNewlines)
        if value.isEmpty { return L("请填写手机号") }
        if value.range(of: phonePattern, options: .regularExpression) == nil {
            return L("请输入正确的 11 位手机号")
        }
        return nil
    }

    static func codeIssue(_ code: String) -> String? {
        let value = code.trimmingCharacters(in: .whitespacesAndNewlines)
        if value.count != 6 || !value.allSatisfy({ $0.isNumber }) {
            return L("验证码为 6 位数字")
        }
        return nil
    }

}
