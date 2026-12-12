//
//  CraneIOSUITests.swift
//  CraneIOSUITests
//

import XCTest

final class CraneIOSUITests: XCTestCase {

    override func setUpWithError() throws {
        continueAfterFailure = false
    }

    /// 四段式导航：能力（核心 / 导航 / 拓展）、组件、业务。
    @MainActor
    func testCapabilitiesTabs() throws {
        let app = XCUIApplication()
        app.launch()

        let tabBar = app.tabBars.firstMatch
        XCTAssertTrue(tabBar.waitForExistence(timeout: 20))
        XCTAssertTrue(tabBar.buttons["能力"].exists)
        XCTAssertTrue(tabBar.buttons["组件"].exists)
        XCTAssertTrue(tabBar.buttons["业务"].exists)
        XCTAssertTrue(tabBar.buttons["我的"].exists)
        attachScreenshot(of: app, name: "01-capabilities")

        app.staticTexts["网络与状态"].firstMatch.tap()
        XCTAssertTrue(app.navigationBars["网络与状态"].waitForExistence(timeout: 8))
        app.buttons["发起请求"].tap()
        XCTAssertTrue(app.staticTexts["请求成功"].waitForExistence(timeout: 8))
        attachScreenshot(of: app, name: "02-network")
        app.navigationBars.buttons.firstMatch.tap()

        app.staticTexts["分页列表"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["第 1 条"].waitForExistence(timeout: 8))
        attachScreenshot(of: app, name: "03-paging")
        app.navigationBars.buttons.firstMatch.tap()

        app.staticTexts["本地存储"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["本地计数"].waitForExistence(timeout: 8))
        attachScreenshot(of: app, name: "04-storage")
        app.navigationBars.buttons.firstMatch.tap()

        app.staticTexts["带参跳转"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["步数"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "05-navargs")
        app.staticTexts["步数 +1 再跳一次"].tap()
        postScreenshot(of: app, name: "06-navargs-second")
        app.navigationBars.buttons.firstMatch.tap()
        app.navigationBars.buttons.firstMatch.tap()

        app.swipeUp()
        postScreenshot(of: app, name: "07-capabilities-bottom")

        tabBar.buttons["组件"].tap()
        XCTAssertTrue(app.staticTexts["组件库整理中"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "08-components")

        tabBar.buttons["业务"].tap()
        XCTAssertTrue(app.staticTexts["业务页面待接入"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "09-business")
    }

    /// 我的：登录、帮助、反馈、设置、关于、退出。
    @MainActor
    func testProfileFlow() throws {
        let app = XCUIApplication()
        app.launch()

        let tabBar = app.tabBars.firstMatch
        XCTAssertTrue(tabBar.waitForExistence(timeout: 20))
        tabBar.buttons["我的"].tap()

        if app.staticTexts["个人账号"].waitForExistence(timeout: 3) {
            app.staticTexts["退出登录"].firstMatch.tap()
        }

        XCTAssertTrue(app.staticTexts["登录 / 注册"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "10-profile-guest")

        app.buttons["登录或注册"].tap()
        XCTAssertTrue(app.navigationBars["登录"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "11-login")

        let account = app.textFields["login.account"]
        XCTAssertTrue(account.waitForExistence(timeout: 5))
        account.tap()
        account.typeText("demo@example.com")

        let password = app.secureTextFields["login.password"]
        password.coordinate(withNormalizedOffset: CGVector(dx: 0.2, dy: 0.5)).tap()
        if !(password.value(forKey: "hasKeyboardFocus") as? Bool ?? false) {
            password.tap()
        }
        password.typeText("123456")
        app.buttons["登录"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["CraneStarter 用户"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "12-login-signed-in")
        app.navigationBars.buttons.firstMatch.tap()

        XCTAssertTrue(app.staticTexts["个人账号"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "13-profile-signed")

        open("帮助中心", in: app, navTitle: "帮助中心")
        app.staticTexts["怎么切换深色模式和界面语言？"].firstMatch.tap()
        sleep(1)
        postScreenshot(of: app, name: "14-help")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.staticTexts["个人账号"].waitForExistence(timeout: 8))

        open("意见反馈", in: app, navTitle: "意见反馈")
        let editor = app.textViews["feedback.content"]
        XCTAssertTrue(editor.waitForExistence(timeout: 5))
        editor.tap()
        editor.typeText("demo feedback")
        postScreenshot(of: app, name: "15-feedback")
        app.buttons["提交"].firstMatch.tap()
        XCTAssertTrue(
            app.staticTexts["提交失败，请检查网络后重试。"].waitForExistence(timeout: 20),
            "示例 API 地址不可达时应走失败分支"
        )
        postScreenshot(of: app, name: "16-feedback-failed")
        app.navigationBars.buttons.firstMatch.tap()
        XCTAssertTrue(app.staticTexts["个人账号"].waitForExistence(timeout: 8))

        open("设置", in: app, navTitle: "设置")
        postScreenshot(of: app, name: "17-settings")

        let dark = app.buttons["深色"].firstMatch
        if dark.waitForExistence(timeout: 3) {
            dark.tap()
            sleep(1)
            postScreenshot(of: app, name: "18-settings-dark")
        }
        let system = app.buttons["跟随系统"].firstMatch
        if system.waitForExistence(timeout: 3) {
            system.tap()
        }

        open("关于我们", in: app, navTitle: "关于")
        XCTAssertTrue(app.staticTexts["版本"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "19-about")
        app.navigationBars.buttons.firstMatch.tap()
        app.navigationBars.buttons.firstMatch.tap()

        app.staticTexts["退出登录"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["登录 / 注册"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "20-signed-out")
    }


    /// 我的 → 四个服务页（未登录也能进）。
    @MainActor
    func testProfileServicePages() throws {
        let app = XCUIApplication()
        app.launch()

        let tabBar = app.tabBars.firstMatch
        XCTAssertTrue(tabBar.waitForExistence(timeout: 20))
        tabBar.buttons["我的"].tap()
        if app.staticTexts["个人账号"].waitForExistence(timeout: 3) {
            app.staticTexts["退出登录"].firstMatch.tap()
        }
        XCTAssertTrue(app.staticTexts["登录 / 注册"].waitForExistence(timeout: 8))

        open("设置", in: app, navTitle: "设置")
        postScreenshot(of: app, name: "30-settings")
        back(in: app)
        XCTAssertTrue(app.staticTexts["登录 / 注册"].waitForExistence(timeout: 8))

        open("关于我们", in: app, navTitle: "关于")
        postScreenshot(of: app, name: "31-about")
        back(in: app)
        XCTAssertTrue(app.staticTexts["登录 / 注册"].waitForExistence(timeout: 8))

        open("意见反馈", in: app, navTitle: "意见反馈")
        postScreenshot(of: app, name: "32-feedback")
        let editor = app.textViews["feedback.content"]
        XCTAssertTrue(editor.waitForExistence(timeout: 5))
        editor.tap()
        editor.typeText("demo feedback")
        app.buttons["提交"].firstMatch.tap()
        XCTAssertTrue(
            app.staticTexts["提交失败，请检查网络后重试。"].waitForExistence(timeout: 25),
            "示例 API 地址不可达时应走失败分支并保留内容"
        )
        postScreenshot(of: app, name: "33-feedback-failed")
        back(in: app)
        XCTAssertTrue(app.staticTexts["登录 / 注册"].waitForExistence(timeout: 8))

        open("帮助中心", in: app, navTitle: "帮助中心")
        app.staticTexts["换手机后数据还在吗？"].firstMatch.tap()
        sleep(1)
        postScreenshot(of: app, name: "34-help-second")
    }


    /// 数据库示例、会员页拦截、关于页四行信息。
    @MainActor
    func testDatabaseMemberAndAbout() throws {
        let app = XCUIApplication()
        app.launch()

        let tabBar = app.tabBars.firstMatch
        XCTAssertTrue(tabBar.waitForExistence(timeout: 20))

        // 本地数据库：新增一条，列表里能看到。
        app.staticTexts["本地数据库"].firstMatch.tap()
        XCTAssertTrue(app.navigationBars["数据库"].waitForExistence(timeout: 8))
        let draft = app.textFields["notes.draft"]
        XCTAssertTrue(draft.waitForExistence(timeout: 5))
        draft.tap()
        draft.typeText("ui test note")
        app.buttons["新增"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["ui test note"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "40-notes")
        app.navigationBars.buttons.firstMatch.tap()

        // 未登录点「登录」行进登录页，登录后再点进会员页。
        open("登录", in: app, navTitle: "登录")
        let account = app.textFields["login.account"]
        XCTAssertTrue(account.waitForExistence(timeout: 5))
        account.tap()
        account.typeText("demo@example.com")
        let password = app.secureTextFields["login.password"]
        password.tap()
        password.typeText("123456")
        app.buttons["登录"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["CraneStarter 用户"].waitForExistence(timeout: 10))
        app.navigationBars.buttons.firstMatch.tap()

        XCTAssertTrue(app.staticTexts["已登录，可进会员页"].waitForExistence(timeout: 8))
        app.staticTexts["登录"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["会员专区"].waitForExistence(timeout: 8))
        postScreenshot(of: app, name: "41-member")
        app.buttons["退出登录"].firstMatch.tap()
        XCTAssertTrue(app.staticTexts["未登录"].waitForExistence(timeout: 8))

        // 关于页四行信息。
        tabBar.buttons["我的"].tap()
        open("关于我们", in: app, navTitle: "关于")
        XCTAssertTrue(app.staticTexts["版本"].waitForExistence(timeout: 8))
        XCTAssertTrue(app.staticTexts["Bundle ID"].exists)
        XCTAssertTrue(app.staticTexts["API 地址"].exists)
        XCTAssertTrue(app.staticTexts["环境"].exists)
        postScreenshot(of: app, name: "42-about")
    }

    private func open(_ name: String, in app: XCUIApplication, navTitle: String) {
        let button = app.buttons[name].firstMatch
        if button.waitForExistence(timeout: 3) {
            button.tap()
        } else {
            app.staticTexts[name].firstMatch.tap()
        }
        XCTAssertTrue(app.navigationBars[navTitle].waitForExistence(timeout: 10), "\(name) 未打开")
    }

    private func back(in app: XCUIApplication) {
        app.navigationBars.buttons.firstMatch.tap()
    }

    private func attachScreenshot(of app: XCUIApplication, name: String) {
        attachScreenshot(of: app, name: name, settling: 0)
    }


    /// 屏幕适配：拓展段入口、断点展示，以及横屏后断点与列数跟着变。
    @MainActor
    func testScreenAdaptationDemo() throws {
        let app = XCUIApplication()
        // 界面语言固定在中文，断言里的中文标题才稳定；不影响 App 内的语言开关。
        app.launchArguments += ["-AppleLanguages", "(zh-Hans)", "-AppleLocale", "zh_CN"]
        app.launch()

        XCTAssertTrue(app.tabBars.firstMatch.waitForExistence(timeout: 20), "首屏没有出现")

        // 拓展章在能力页最下面，滚到能点为止再点。入口的 label 是标题＋副标题拼起来的，只能用包含匹配。
        let adaptLabel = NSPredicate(format: "label CONTAINS '适配' OR label CONTAINS[c] 'adaptation'")
        let row = app.buttons.matching(adaptLabel).firstMatch
        XCTAssertTrue(row.waitForExistence(timeout: 10), "能力页找不到屏幕适配入口")

        for _ in 0..<8 where !row.isHittable {
            app.swipeUp()
        }
        XCTAssertTrue(row.isHittable, "屏幕适配入口滚不到可点位置")
        row.tap()

        let widthRow = app.staticTexts.matching(NSPredicate(format: "label CONTAINS '窗口' OR label CONTAINS[c] 'width'")).firstMatch
        XCTAssertTrue(widthRow.waitForExistence(timeout: 10), "没有进入屏幕适配页")
        postScreenshot(of: app, name: "42-adapt-portrait")

        XCUIDevice.shared.orientation = .landscapeLeft
        sleep(3)
        // 横屏窗口变宽，断点应当从 SM 跨到 MD，网格从 2 列变 3 列。
        let gridLine = app.staticTexts.matching(NSPredicate(format: "label CONTAINS '3 per row' OR label CONTAINS '3 列'")).firstMatch
        XCTAssertTrue(gridLine.waitForExistence(timeout: 10), "横屏后网格列数没有跟着断点变化")
        postScreenshot(of: app, name: "43-adapt-landscape")

        XCUIDevice.shared.orientation = .portrait
        sleep(1)
    }

    /// 账号三页：登录（账密 / 验证码）、注册（邮箱 / 手机号）、找回密码（邮箱 / 手机号）。
    /// 只走界面与切换，不发真实请求，离线也能跑。
    @MainActor
    func testAuthScreens() throws {
        let app = XCUIApplication()
        app.launch()

        let tabBar = app.tabBars.firstMatch
        XCTAssertTrue(tabBar.waitForExistence(timeout: 20))
        tabBar.buttons["我的"].tap()

        if app.staticTexts["个人账号"].waitForExistence(timeout: 3) {
            app.staticTexts["退出登录"].firstMatch.tap()
        }

        XCTAssertTrue(app.buttons["登录或注册"].waitForExistence(timeout: 8))
        app.buttons["登录或注册"].tap()
        XCTAssertTrue(app.navigationBars["登录"].waitForExistence(timeout: 8))

        // 协议默认不勾选，点一下必须真的变勾选
        let agreement = app.buttons["auth.agreement"]
        XCTAssertTrue(agreement.waitForExistence(timeout: 5))
        let before = agreement.value as? String
        postScreenshot(of: app, name: "auth-00-login-unchecked")

        // 没勾就点登录：弹协议确认框，取消后仍是未勾选
        let account = app.textFields["login.account"]
        account.tap()
        account.typeText("demo@example.com")
        let password = app.secureTextFields["login.password"]
        password.tap()
        password.typeText("123456")
        app.buttons["登录"].firstMatch.tap()
        let alert = app.alerts.firstMatch
        XCTAssertTrue(alert.waitForExistence(timeout: 5), "未勾选点登录应弹协议确认框")
        postScreenshot(of: app, name: "auth-00b-agreement-alert")
        alert.buttons.firstMatch.tap()
        XCTAssertFalse(alert.waitForExistence(timeout: 2), "取消后弹窗应关闭")
        XCTAssertEqual(agreement.value as? String, before, "取消不应改变勾选状态")

        agreement.tap()
        XCTAssertNotEqual(agreement.value as? String, before, "协议勾选框点击后状态应变化")
        postScreenshot(of: app, name: "auth-01-login-password")

        app.buttons["验证码登录"].firstMatch.tap()
        XCTAssertTrue(app.textFields["login.phone"].waitForExistence(timeout: 5))
        postScreenshot(of: app, name: "auth-02-login-phone")

        // 注册、找回密码只在官网做：原生端只留入口，点开是浏览器，没有原生页面
        let registerEntry = app.descendants(matching: .any).matching(identifier: "注册新账号").firstMatch
        let forgotEntry = app.descendants(matching: .any).matching(identifier: "忘记密码").firstMatch
        XCTAssertTrue(registerEntry.waitForExistence(timeout: 5), "登录页应保留注册入口")
        XCTAssertTrue(forgotEntry.waitForExistence(timeout: 2), "登录页应保留找回密码入口")
        XCTAssertFalse(app.navigationBars["注册"].exists)
        XCTAssertFalse(app.navigationBars["找回密码"].exists)
        postScreenshot(of: app, name: "auth-03-login-links")

        // 协议文案必须存在且可点，点开效果由 testAgreementLinkOpens 单独验证
        let termsText = app.descendants(matching: .any).matching(identifier: "《用户协议》").firstMatch
        let privacyText = app.descendants(matching: .any).matching(identifier: "《隐私政策》").firstMatch
        XCTAssertTrue(termsText.waitForExistence(timeout: 5))
        XCTAssertTrue(privacyText.exists)
    }

    /// 单独验证点协议能弹出应用内网页，不依赖系统 Safari。
    func testAgreementLinkOpens() throws {
        let app = XCUIApplication()
        app.launch()

        let tabBar = app.tabBars.firstMatch
        XCTAssertTrue(tabBar.waitForExistence(timeout: 20))
        tabBar.buttons["我的"].tap()

        let loginEntry = app.buttons["登录或注册"]
        XCTAssertTrue(loginEntry.waitForExistence(timeout: 8))
        loginEntry.tap()

        let terms = app.descendants(matching: .any).matching(identifier: "《用户协议》").firstMatch
        XCTAssertTrue(terms.waitForExistence(timeout: 5))
        terms.tap()
        sleep(2)
        postScreenshot(of: app, name: "auth-link-after-tap")

        XCTAssertTrue(app.navigationBars["用户协议"].waitForExistence(timeout: 8), "应弹出应用内协议页")
        XCTAssertTrue(app.buttons["关闭"].exists, "协议页应有关闭按钮")
    }

    private func postScreenshot(of app: XCUIApplication, name: String) {
        attachScreenshot(of: app, name: name, settling: 1.2)
    }

    private func attachScreenshot(of app: XCUIApplication, name: String, settling: TimeInterval) {
        if settling > 0 { sleep(UInt32(settling)) }
        let attachment = XCTAttachment(screenshot: app.screenshot())
        attachment.name = name
        attachment.lifetime = .keepAlways
        add(attachment)
    }
}
