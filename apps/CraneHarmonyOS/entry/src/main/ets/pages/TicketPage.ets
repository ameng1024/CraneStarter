import { AppContainer } from 'common';
import { CraneCard } from '../components/Common';
import { accentColor } from '../core/Accent';

interface Ticket {
  id: string;
  kind: string;
  content: string;
  status: string;
}
interface TicketList {
  items: Ticket[];
  more: boolean;
}
interface Reply {
  id: number;
  staff: boolean;
  content: string;
}
interface FollowUp {
  content: string;
}

@ComponentV2
export struct TicketPage {
  @Param ticketId: string = '';
  private app: AppContainer = AppContainer.get();
  @Local items: Ticket[] = [];
  @Local selected: Ticket | undefined = undefined;
  @Local replies: Reply[] = [];
  @Local page: number = 1;
  @Local more: boolean = false;
  @Local draft: string = '';
  @Local busy: boolean = false;
  @Local failed: boolean = false;

  aboutToAppear(): void {
    void this.load();
  }

  private async load(send: boolean = false, refreshTicket: boolean = false): Promise<void> {
    const token = this.app.session.token;
    if (this.busy || !token) {
      return;
    }
    this.busy = true;
    this.failed = false;
    try {
      const reloadId = refreshTicket && this.selected ? this.selected.id : this.ticketId;
      if (reloadId && (!this.selected || refreshTicket)) {
        const linked = await this.app.api.get<Ticket>('/api/v1/tickets/' + encodeURIComponent(reloadId));
        if (token !== this.app.session.token) { return; }
        this.selected = linked;
      }
      if (this.selected) {
        const path = '/api/v1/tickets/' + encodeURIComponent(this.selected.id) + '/replies';
        if (send) {
          const body: FollowUp = { content: this.draft.trim() };
          await this.app.api.acknowledge(path, body);
          this.draft = '';
        }
        const replies = await this.app.api.get<Reply[]>(path);
        if (token === this.app.session.token) {
          this.replies = replies;
        }
      } else {
        this.items = [];
        const data = await this.app.api.get<TicketList>('/api/v1/tickets', { 'page': String(this.page) });
        if (token === this.app.session.token) {
          this.items = data.items;
          this.more = data.more;
        }
      }
    } catch {
      this.failed = true;
    } finally {
      this.busy = false;
    }
  }

  build() {
    Scroll() {
      Column({ space: 16 }) {
        if (!this.app.session.token) {
          Text($r('app.string.me_signin'))
        } else {
          if (this.busy) {
            LoadingProgress().width(32).height(32)
          }
          if (this.failed) {
            Text($r('app.string.ticket_failed')).fontColor(accentColor())
          }
          if (this.selected) {
            if (!this.ticketId) {
              Button($r('app.string.ticket_tickets'), { buttonStyle: ButtonStyleMode.TEXTUAL })
                .enabled(!this.busy)
                .onClick(() => { this.selected = undefined; this.draft = ''; void this.load(); })
            }
            CraneCard() {
              Text(this.selected.status === 'pending' ? $r('app.string.ticket_open') : $r('app.string.ticket_closed'))
                .fontColor(accentColor()).width('100%')
              Text(this.selected.content).width('100%').margin({ top: 8 })
            }
            ForEach(this.replies, (reply: Reply) => {
              CraneCard() {
                Text(reply.staff ? $r('app.string.ticket_staff') : $r('app.string.ticket_me'))
                  .fontColor(accentColor()).width('100%')
                Text(reply.content).width('100%').margin({ top: 8 })
              }
            }, (reply: Reply) => String(reply.id))
            if (this.selected.status === 'pending') {
              TextArea({ text: this.draft, placeholder: $r('app.string.ticket_follow') })
                .maxLength(1000).height(110).onChange((value: string) => { this.draft = value; })
              Button($r('app.string.ticket_send')).enabled(this.draft.trim().length > 0)
                .onClick(() => { void this.load(true); })
            }
          } else {
            if (!this.busy && !this.failed && this.items.length === 0) {
              Text($r('app.string.ticket_empty'))
            }
            ForEach(this.items, (item: Ticket) => {
              Column() {
                CraneCard() {
                  Row({ space: 10 }) {
                    Text(item.kind)
                    Text(item.status === 'pending' ? $r('app.string.ticket_open') : $r('app.string.ticket_closed'))
                      .fontColor(accentColor())
                  }.width('100%')
                  Text(item.content).maxLines(3).width('100%').margin({ top: 8 })
                }
              }.onClick(() => {
                this.selected = item;
                this.replies = [];
                void this.load();
              })
            }, (item: Ticket) => item.id + item.status)
            Row({ space: 12 }) {
              if (this.page > 1) {
                Button($r('app.string.ticket_prev')).onClick(() => { this.page--; void this.load(); })
              }
              if (this.more) {
                Button($r('app.string.ticket_next')).onClick(() => { this.page++; void this.load(); })
              }
            }
          }
          Button($r('app.string.ticket_refresh'), { buttonStyle: ButtonStyleMode.TEXTUAL })
            .onClick(() => { void this.load(false, true); })
        }
      }.width('100%').padding(20).enabled(!this.busy)
    }.width('100%').height('100%').align(Alignment.Top)
  }
}
