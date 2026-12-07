import { HomePage } from './HomePage';
import { SettingsPage } from './SettingsPage';
import { AboutPage } from './AboutPage';

@Entry
@ComponentV2
struct Index {
  @Local currentIndex: number = 0;
  private pathStack: NavPathStack = new NavPathStack();

  @Builder
  tabItem(title: ResourceStr, icon: Resource, index: number) {
    Column({ space: 3 }) {
      SymbolGlyph(icon)
        .fontSize(22)
        .fontColor([this.currentIndex === index ? $r('app.color.accent') : $r('app.color.text_tertiary')])
      Text(title)
        .fontSize(10)
        .fontColor(this.currentIndex === index ? $r('app.color.accent') : $r('app.color.text_tertiary'))
    }
    .width('100%')
    .height(54)
    .justifyContent(FlexAlign.Center)
  }

  @Builder
  destination(name: string) {
    if (name === 'about') {
      NavDestination() {
        AboutPage()
      }
      .title($r('app.string.about_title'))
      .backgroundColor($r('app.color.background'))
    }
  }

  build() {
    Navigation(this.pathStack) {
      Tabs({ barPosition: BarPosition.End }) {
        TabContent() {
          HomePage()
        }
        .tabBar(this.tabItem($r('app.string.tab_home'), $r('sys.symbol.house'), 0))

        TabContent() {
          SettingsPage({ pathStack: this.pathStack })
        }
        .tabBar(this.tabItem($r('app.string.tab_settings'), $r('sys.symbol.gearshape'), 1))
      }
      .barMode(BarMode.Fixed)
      .barHeight(58)
      .barBackgroundColor($r('app.color.surface'))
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
  }
}
