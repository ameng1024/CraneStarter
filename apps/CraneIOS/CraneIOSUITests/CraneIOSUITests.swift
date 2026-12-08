//
//  CraneIOSUITests.swift
//  CraneIOSUITests
//
//  Created by ameng on 2026/12/7.
//

import XCTest

final class CraneIOSUITests: XCTestCase {

    override func setUpWithError() throws {
        // Put setup code here. This method is called before the invocation of each test method in the class.

        // In UI tests it is usually best to stop immediately when a failure occurs.
        continueAfterFailure = false

        // In UI tests it’s important to set the initial state - such as interface orientation - required for your tests before they run. The setUp method is a good place to do this.
    }

    override func tearDownWithError() throws {
        // Put teardown code here. This method is called after the invocation of each test method in the class.
    }

    @MainActor
    func testNavigationAndAppearance() throws {
        let app = XCUIApplication()
        app.launch()

        XCTAssertTrue(app.staticTexts["CraneStarter"].waitForExistence(timeout: 15))
        attachScreenshot(of: app, name: "01-home")

        let tabBar = app.tabBars.firstMatch
        XCTAssertTrue(tabBar.waitForExistence(timeout: 5))
        tabBar.buttons["我的"].tap()
        XCTAssertTrue(app.navigationBars["我的"].waitForExistence(timeout: 5))
        attachScreenshot(of: app, name: "02-profile")

        app.buttons["个人信息"].tap()
        XCTAssertTrue(app.navigationBars["个人信息"].waitForExistence(timeout: 5))
        attachScreenshot(of: app, name: "03-profile-detail")
        app.navigationBars["个人信息"].buttons.firstMatch.tap()

        app.buttons["设置"].firstMatch.tap()
        XCTAssertTrue(app.navigationBars["设置"].waitForExistence(timeout: 5))
        attachScreenshot(of: app, name: "04-settings")

        let dark = app.buttons["深色"].firstMatch
        if dark.waitForExistence(timeout: 3) {
            dark.tap()
        }
        attachScreenshot(of: app, name: "05-dark")

        let about = app.buttons["关于"].firstMatch
        if about.waitForExistence(timeout: 3) {
            about.tap()
        }
        XCTAssertTrue(app.staticTexts["版本"].waitForExistence(timeout: 5))
        attachScreenshot(of: app, name: "06-about")
    }

    private func attachScreenshot(of app: XCUIApplication, name: String) {
        let attachment = XCTAttachment(screenshot: app.screenshot())
        attachment.name = name
        attachment.lifetime = .keepAlways
        add(attachment)
    }

    @MainActor
    func testLaunchPerformance() throws {
        // This measures how long it takes to launch your application.
        measure(metrics: [XCTApplicationLaunchMetric()]) {
            XCUIApplication().launch()
        }
    }
}
