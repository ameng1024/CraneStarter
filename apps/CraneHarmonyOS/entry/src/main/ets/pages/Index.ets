import { PasswordLoginPage } from './PasswordLoginPage';
import { GuidePage } from './GuidePage';
import { accentColor } from '../core/Accent';
import { AccountPage } from './AccountPage';
import { AccountForm } from './AccountForm';
import { InboxPage, MessagePage } from './InboxPage';
import { CapabilitiesPage } from './CapabilitiesPage';
import { ComponentsPage } from './ComponentsPage';
import { BusinessPage } from './BusinessPage';
import { ProfilePage } from './ProfilePage';
import { SettingsPage } from './SettingsPage';
import { OnlinePage } from './OnlinePage';
import { LegalDoc } from '../core/WebLinks';
import { AboutPage } from './AboutPage';
import { HelpPage } from './HelpPage';
import { TicketPage } from './TicketPage';
import { FeedbackPage } from './FeedbackPage';
import { LoginPage, MemberPage } from './LoginPage';
import { NetworkDemoPage } from './demo/NetworkDemoPage';
import { DatabaseDemoPage } from './demo/DatabaseDemoPage';
import { PagingDemoPage } from './demo/PagingDemoPage';
import { StorageDemoPage } from './demo/StorageDemoPage';
import { NavArgsDemoPage } from './demo/NavArgsDemoPage';
import { NavResultDemoPage } from './demo/NavResultDemoPage';
import { ScreenAdaptDemoPage } from './demo/ScreenAdaptDemoPage';
import { window } from '@kit.ArkUI';
import { AppContainer, AppUpdateStore } from 'common';
import { AppUpdateOverlay } from '../components/AppUpdateOverlay';

/** 带参跳转的参数包：ArkTS 的类型化对象，不用拼字符串。 */
export class NavArgsParam {
  step: number;

  constructor(step: number) {
    this.step = step;
  }
}

/**
 * 一条导航管全部页面：底部四个 Tab（能力、组件、业务、我的）是一级页面，
 * 示例页、设置、帮助、反馈、关于、登录都压在同一条返回栈上。
 * 路由名集中在这里声明，新增页面只改这一处和下面的 destination。
 */
@Entry
@ComponentV2
struct Index {
  @Local currentIndex: number = 0;
  @Local lastResult: string = '';
  /** 当前窗口宽度（vp）：屏幕适配的唯一输入，窗口变化时由 windowSizeChange 刷新。 */
  @Local windowWidthVp: number = 360;
  private pathStack: NavPathStack = new NavPathStack();
  private readonly updates: AppUpdateStore = AppContainer.get().updates;

  aboutToAppear(): void {
    // 启动静默检查版本；失败不打扰，强制/可选提示由服务端策略决定。
    this.updates.check();
    window.getLastWindow(getContext(this)).then((win: window.Window) => {
      this.windowWidthVp = this.getUIContext().px2vp(win.getWindowProperties().windowRect.width);
      win.on('windowSizeChange', (size: window.Size) => {
        this.windowWidthVp = this.getUIContext().px2vp(size.width);
      });
    }).catch(() => {
      // 拿不到窗口信息时保持默认宽度，断点按 SM 处理，页面仍然可用。
    });
  }

  /** 有更新提示时先处理提示：可选更新按返回收起，强制更新拦住返回。 */
  onBackPress(): boolean {
    if (this.updates.hasPrompt) {
      this.updates.dismissPrompt();
      return true;
    }
    return false;
  }

  @Builder
  tabItem(title: ResourceStr, icon: Resource, index: number) {
    Column({ space: 3 }) {
      SymbolGlyph(icon)
        .fontSize(22)
        .fontColor([this.currentIndex === index ? accentColor() : $r('app.color.text_tertiary')])
      Text(title)
        .fontSize(10)
        .fontWeight(this.currentIndex === index ? FontWeight.Medium : FontWeight.Normal)
        .fontColor(this.currentIndex === index ? accentColor() : $r('app.color.text_tertiary'))
    }
    .width('100%')
    .height(52)
    .justifyContent(FlexAlign.Center)
  }

  @Builder
  destination(name: string, param: object) {
    if (name === 'network') {
      NavDestination() {
        NetworkDemoPage()
      }
      .title($r('app.string.demo_network_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'paging') {
      NavDestination() {
        PagingDemoPage()
      }
      .title($r('app.string.demo_paging_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'database') {
      NavDestination() {
        DatabaseDemoPage()
      }
      .title($r('app.string.demo_database_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'storage') {
      NavDestination() {
        StorageDemoPage()
      }
      .title($r('app.string.demo_storage_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'navArgs') {
      NavDestination() {
        NavArgsDemoPage({
          step: (param as NavArgsParam).step,
          pathStack: this.pathStack
        })
      }
      .title($r('app.string.demo_nav_args_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'navResult') {
      NavDestination() {
        NavResultDemoPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.demo_nav_result_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'profileEdit') {
      NavDestination() {
        AccountPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.me_profile'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'security') {
      NavDestination() {
        AccountPage({ pathStack: this.pathStack, security: true })
      }
      .title($r('app.string.me_security'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'messages') {
      NavDestination() {
        InboxPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.me_messages'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'message') {
      NavDestination() {
        MessagePage({ messageId: String(param) })
      }
      .title($r('app.string.me_message'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'guide') {
      NavDestination() {
        GuidePage({ pathStack: this.pathStack })
      }
      .title($r('app.string.me_guide'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'socialBind') {
      NavDestination() {
        AccountForm({ pathStack: this.pathStack, action: name, bindTicket: String(param) })
      }
      .title($r('app.string.me_phone'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'register') {
      NavDestination() {
        AccountForm({ pathStack: this.pathStack, action: name })
      }
      .title($r('app.string.auth_register_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'reset') {
      NavDestination() {
        AccountForm({ pathStack: this.pathStack, action: name })
      }
      .title($r('app.string.auth_reset_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'phone') {
      NavDestination() {
        AccountForm({ pathStack: this.pathStack, action: name })
      }
      .title($r('app.string.me_phone'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'email') {
      NavDestination() {
        AccountForm({ pathStack: this.pathStack, action: name })
      }
      .title($r('app.string.me_email'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'password') {
      NavDestination() {
        AccountForm({ pathStack: this.pathStack, action: name })
      }
      .title($r('app.string.me_password'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'delete') {
      NavDestination() {
        AccountForm({ pathStack: this.pathStack, action: name, username: String(param) })
      }
      .title($r('app.string.me_delete'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'online') {
      NavDestination() {
        OnlinePage({ document: param as LegalDoc })
      }
      .title((param as LegalDoc).title)
      .backgroundColor($r('app.color.background'))
    } else if (name === 'passwordLogin') {
      NavDestination() {
        PasswordLoginPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.auth_login_tab_password'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'login') {
      LoginPage({ pathStack: this.pathStack })
    } else if (name === 'member') {
      NavDestination() {
        MemberPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.demo_member_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'screenAdapt') {
      NavDestination() {
        ScreenAdaptDemoPage({ widthVp: this.windowWidthVp })
      }
      .title($r('app.string.demo_screen_adapt_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'settings') {
      NavDestination() {
        SettingsPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.settings_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'help') {
      NavDestination() {
        HelpPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.help_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'tickets') {
      NavDestination() {
        TicketPage()
      }
      .title($r('app.string.ticket_tickets'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'feedback') {
      NavDestination() {
        FeedbackPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.feedback_title'))
      .backgroundColor($r('app.color.background'))
    } else if (name === 'about') {
      NavDestination() {
        AboutPage({ pathStack: this.pathStack })
      }
      .title($r('app.string.about_title'))
      .backgroundColor($r('app.color.background'))
    }
  }

  build() {
    Stack() {
      Navigation(this.pathStack) {
        Tabs({ barPosition: BarPosition.End }) {
          TabContent() {
            CapabilitiesPage({
              pathStack: this.pathStack,
              lastResult: this.lastResult,
              onResult: (value: string) => {
                this.lastResult = value;
              }
            })
          }
          .tabBar(this.tabItem($r('app.string.tab_capabilities'), $r('sys.symbol.list_bullet'), 0))

          TabContent() {
            ComponentsPage()
          }
          .tabBar(this.tabItem($r('app.string.tab_components'), $r('sys.symbol.square_grid_2x2'), 1))

          TabContent() {
            BusinessPage()
          }
          .tabBar(this.tabItem($r('app.string.tab_business'), $r('sys.symbol.briefcase'), 2))

          TabContent() {
            ProfilePage({ pathStack: this.pathStack })
          }
          .tabBar(this.tabItem($r('app.string.tab_profile'), $r('sys.symbol.person'), 3))
        }
        .barMode(BarMode.Fixed)
        .barHeight(56)
        .scrollable(false)
        .barBackgroundColor($r('app.color.surface'))
        .divider({ strokeWidth: 0.5, color: $r('app.color.divider'), startMargin: 0, endMargin: 0 })
        .onChange((index: number) => {
          this.currentIndex = index;
        })
        .width('100%')
        .height('100%')
        .backgroundColor($r('app.color.background'))
      }
      .mode(NavigationMode.Stack)
      .hideTitleBar(true)
      .navDestination(this.destination)
      .backgroundColor($r('app.color.background'))

      if (this.updates.hasPrompt) {
        AppUpdateOverlay({
          forceUpdate: this.updates.isForceUpdate,
          currentVersion: this.updates.promptCurrentVersion,
          latestVersion: this.updates.promptLatestVersion,
          releaseNote: this.updates.promptReleaseNote,
          downloadUrl: this.updates.promptDownloadUrl,
          onDismiss: () => {
            this.updates.dismissPrompt();
          }
        })
      }
    }
    .width('100%')
    .height('100%')
    .backgroundColor($r('app.color.background'))
  }
}
