import { TicketPage } from './TicketPage';
import { accentColor } from '../core/Accent';
import { AppContainer } from 'common';
import { Account, Message } from '../core/Account';

@ComponentV2
export struct InboxPage {
  @Require @Param pathStack: NavPathStack;
  @Local items: Message[] = [];
  @Local unread: number = 0;
  @Local total: number = 0;
  @Local busy: boolean = false;
  @Local failed: boolean = false;
  private page: number = 0;
  private app: AppContainer = AppContainer.get();

  private async load(next: number, markAll: boolean = false): Promise<void> {
    const token = this.app.session.token;
    if (!token || this.busy) {
      return;
    }
    this.busy = true;
    this.failed = false;
    try {
      if (markAll) {
        await Account.markRead();
      }
      const data = await Account.inbox(next);
      if (token === this.app.session.token) {
        this.items = next === 1 ? data.items : this.items.concat(data.items);
        this.page = next;
        this.total = data.total;
        this.unread = data.unread;
      }
    } catch {
      this.failed = true;
    } finally {
      this.busy = false;
    }
  }

  build() {
    Column({ space: 12 }) {
      if (!this.app.session.token) {
        Button($r('app.string.me_signin')).onClick(() => this.pathStack.replacePathByName('login', ''))
      } else {
        if (this.unread > 0) {
          Row() {
            Text($r('app.string.me_unread'))
            Text(' ' + this.unread).fontColor(accentColor())
            Blank()
            Button($r('app.string.me_read_all'), { buttonStyle: ButtonStyleMode.TEXTUAL })
              .enabled(!this.busy).onClick(() => { void this.load(1, true); })
          }.width('100%')
        }
        if (this.failed) {
          Text($r('app.string.me_failed'))
          Button($r('app.string.retry')).onClick(() => { void this.load(1); })
        } else if (!this.busy && !this.items.length) {
          Text($r('app.string.me_empty')).fontColor($r('app.color.text_secondary')).margin({ top: 50 })
        }
        List() {
          ForEach(this.items, (item: Message) => {
            ListItem() {
              Column({ space: 6 }) {
                Text(item.title).fontWeight(item.read_at ? FontWeight.Normal : FontWeight.Bold)
                Row({ space: 10 }) {
                  if (!item.read_at) {
                    Text($r('app.string.me_unread')).fontColor(accentColor()).fontSize(13)
                  }
                  Text(item.created_at).fontSize(13).fontColor($r('app.color.text_secondary'))
                }
              }.alignItems(HorizontalAlign.Start).width('100%').padding({ top: 16, bottom: 16 })
                .onClick(() => this.pathStack.pushPathByName('message', item.id))
            }
          }, (item: Message) => item.id + (item.read_at || ''))
          if (this.items.length < this.total && !this.busy && !this.failed) {
            ListItem() {
              Button($r('app.string.me_more'), { buttonStyle: ButtonStyleMode.TEXTUAL })
                .width('100%').onClick(() => { void this.load(this.page + 1); })
            }
          }
        }.layoutWeight(1).width('100%').divider({ strokeWidth: 0.5, color: $r('app.color.divider') })
        if (this.busy) {
          LoadingProgress().width(36)
        }
      }
    }.padding(16).height('100%').width('100%')
    .onVisibleAreaChange([0], (visible: boolean) => {
      if (visible) {
        void this.load(1);
      }
    })
  }
}

@ComponentV2
export struct MessagePage {
  @Require @Param messageId: string;
  @Local data?: Message;
  @Local failed: boolean = false;
  private app: AppContainer = AppContainer.get();

  aboutToAppear(): void {
    void this.load();
  }

  private async load(): Promise<void> {
    this.failed = false;
    const token = this.app.session.token;
    try {
      const result = await this.app.api.get<Message>('/api/v1/messages/' + encodeURIComponent(this.messageId));
      if (token && token === this.app.session.token) {
        this.data = result;
        if (!result.read_at) {
          await Account.markRead(this.messageId);
        }
      }
    } catch {
      this.failed = true;
    }
  }

  build() {
    if (this.data?.ticket_id && this.app.session.token && !this.failed) {
      TicketPage({ ticketId: this.data.ticket_id })
    } else {
      Scroll() {
        Column({ space: 18 }) {
          if (this.data && this.app.session.token) {
            Text(this.data.title).fontSize(22).fontWeight(FontWeight.Bold)
            Text(this.data.created_at).fontSize(14).fontColor($r('app.color.text_secondary'))
            Text(this.data.content ?? '').lineHeight(26).copyOption(CopyOptions.InApp)
          }
          if (this.failed) {
            Text(this.data ? $r('app.string.me_mark_failed') : $r('app.string.me_failed'))
              .fontSize(14).fontColor($r('app.color.text_secondary'))
            Button($r('app.string.retry')).onClick(() => { void this.load(); })
          } else if (!this.data) {
            LoadingProgress().width(36)
          }
        }.alignItems(HorizontalAlign.Start).width('100%').padding(20)
      }.align(Alignment.Top).height('100%').width('100%')
    }
  }
}
