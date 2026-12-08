import { relationalStore } from '@kit.ArkData';
import { common } from '@kit.AbilityKit';
import { CraneCard, PrimaryButton, QuietButton } from '../../components/Common';

/** 一条本地记录，对应 demo_note 表的一行。 */
class NoteRow {
  id: number;
  body: string;
  createdAt: number;

  constructor(id: number, body: string, createdAt: number) {
    this.id = id;
    this.body = body;
    this.createdAt = createdAt;
  }
}

const STORE_CONFIG: relationalStore.StoreConfig = {
  name: 'crane_demo.db',
  securityLevel: relationalStore.SecurityLevel.S1
};

const SQL_CREATE: string =
  'CREATE TABLE IF NOT EXISTS demo_note (id INTEGER PRIMARY KEY AUTOINCREMENT, body TEXT NOT NULL, created_at INTEGER NOT NULL)';

const SQL_SELECT: string = 'SELECT id, body, created_at FROM demo_note ORDER BY created_at DESC';

/**
 * 数据库示例：关系型数据库落盘，支持新增、删除、清空，列表按时间倒序。
 * 关掉应用再进来数据还在，和安卓端 Room、iOS 端 SwiftData 是两个端上的同一件事。
 */
@ComponentV2
export struct DatabaseDemoPage {
  @Local notes: NoteRow[] = [];
  @Local draft: string = '';
  private store: relationalStore.RdbStore | undefined = undefined;

  aboutToAppear(): void {
    this.prepare();
  }

  private async prepare(): Promise<void> {
    const context = this.getUIContext().getHostContext() as common.UIAbilityContext;
    const store = await relationalStore.getRdbStore(context, STORE_CONFIG);
    await store.executeSql(SQL_CREATE);
    this.store = store;
    this.reload();
  }

  private reload(): void {
    const store = this.store;
    if (store === undefined) {
      return;
    }
    store.querySql(SQL_SELECT)
      .then((resultSet: relationalStore.ResultSet) => {
        const rows: NoteRow[] = [];
        while (resultSet.goToNextRow()) {
          rows.push(new NoteRow(
            resultSet.getLong(resultSet.getColumnIndex('id')),
            resultSet.getString(resultSet.getColumnIndex('body')),
            resultSet.getLong(resultSet.getColumnIndex('created_at'))
          ));
        }
        resultSet.close();
        this.notes = rows;
      })
      .catch(() => {
        this.notes = [];
      });
  }

  private addNote(): void {
    const text = this.draft.trim();
    const store = this.store;
    if (text.length === 0 || store === undefined) {
      return;
    }
    const bucket: relationalStore.ValuesBucket = {
      'body': text,
      'created_at': Date.now()
    };
    store.insert('demo_note', bucket)
      .then(() => {
        this.draft = '';
        this.reload();
      })
      .catch(() => {
      });
  }

  private deleteNote(id: number): void {
    const store = this.store;
    if (store === undefined) {
      return;
    }
    const predicates = new relationalStore.RdbPredicates('demo_note');
    predicates.equalTo('id', id);
    store.delete(predicates)
      .then(() => {
        this.reload();
      })
      .catch(() => {
      });
  }

  private clearAll(): void {
    const store = this.store;
    if (store === undefined) {
      return;
    }
    store.executeSql('DELETE FROM demo_note')
      .then(() => {
        this.reload();
      })
      .catch(() => {
      });
  }

  private timeLabel(createdAt: number): string {
    const date = new Date(createdAt);
    const pad = (value: number): string => value < 10 ? `0${value}` : `${value}`;
    return `${pad(date.getHours())}:${pad(date.getMinutes())}:${pad(date.getSeconds())}`;
  }

  @Builder
  inputCard() {
    CraneCard() {
      Column({ space: 12 }) {
        Row() {
          Text($r('app.string.demo_database_title'))
            .fontSize(16)
            .fontWeight(FontWeight.Medium)
            .fontColor($r('app.color.text_primary'))
            .layoutWeight(1)
          Text('RDB')
            .fontSize(11)
            .fontColor($r('app.color.secondary'))
            .padding({ left: 10, right: 10, top: 4, bottom: 4 })
            .backgroundColor($r('app.color.secondary_soft'))
            .borderRadius(9)
        }
        .width('100%')

        Row({ space: 10 }) {
          TextInput({ text: this.draft, placeholder: $r('app.string.demo_database_placeholder') })
            .fontSize(15)
            .placeholderFont({ size: 15 })
            .height(46)
            .borderRadius(12)
            .backgroundColor($r('app.color.surface_muted'))
            .padding({ left: 14, right: 14 })
            .layoutWeight(1)
            .onChange((value: string) => {
              this.draft = value;
            })
            .onSubmit(() => {
              this.addNote();
            })

          Column() {
            PrimaryButton({
              title: $r('app.string.demo_database_add'),
              isEnabled: this.draft.trim().length > 0,
              onTap: () => {
                this.addNote();
              }
            })
          }
          .width(86)
        }
        .width('100%')

        Text($r('app.string.demo_database_hint'))
          .fontSize(12)
          .fontColor($r('app.color.text_tertiary'))
          .width('100%')
      }
      .width('100%')
      .alignItems(HorizontalAlign.Start)
    }
  }

  @Builder
  listCard() {
    CraneCard() {
      if (this.notes.length === 0) {
        Column({ space: 6 }) {
          SymbolGlyph($r('sys.symbol.archivebox'))
            .fontSize(22)
            .fontColor([$r('app.color.text_tertiary')])
          Text($r('app.string.demo_database_empty'))
            .fontSize(14)
            .fontColor($r('app.color.text_secondary'))
        }
        .width('100%')
        .padding({ top: 20, bottom: 20 })
      } else {
        Column({ space: 0 }) {
          ForEach(this.notes, (note: NoteRow) => {
            Column({ space: 4 }) {
              Row({ space: 10 }) {
                Column({ space: 2 }) {
                  Text(note.body)
                    .fontSize(15)
                    .fontColor($r('app.color.text_primary'))
                    .maxLines(2)
                    .textOverflow({ overflow: TextOverflow.Ellipsis })
                    .width('100%')
                  Text(this.timeLabel(note.createdAt))
                    .fontSize(11)
                    .fontColor($r('app.color.text_tertiary'))
                    .width('100%')
                }
                .alignItems(HorizontalAlign.Start)
                .layoutWeight(1)

                Text($r('app.string.action_delete'))
                  .fontSize(13)
                  .fontColor($r('app.color.warning'))
                  .padding({ left: 8, right: 4, top: 6, bottom: 6 })
                  .onClick(() => {
                    this.deleteNote(note.id);
                  })
              }
              .width('100%')
              .padding({ top: 10, bottom: 10 })

              Divider()
                .color($r('app.color.divider'))
            }
            .width('100%')
          }, (note: NoteRow) => note.id.toString())
        }
        .width('100%')
      }
    }
  }

  build() {
    Scroll() {
      Column({ space: 28 }) {
        this.inputCard()
        this.listCard()

        Column({ space: 10 }) {
          if (this.notes.length > 0) {
            Text($r('app.string.demo_database_count', this.notes.length))
              .fontSize(12)
              .fontColor($r('app.color.text_tertiary'))
              .width('100%')
            QuietButton({
              title: $r('app.string.demo_database_clear'),
              destructive: true,
              onTap: () => {
                this.clearAll();
              }
            })
          }
        }
        .width('100%')
      }
      .width('100%')
      .padding({ left: 20, right: 20, top: 12, bottom: 24 })
    }
    .width('100%')
    .height('100%')
    .align(Alignment.Top)
    .scrollBar(BarState.Off)
    .backgroundColor($r('app.color.background'))
  }
}
