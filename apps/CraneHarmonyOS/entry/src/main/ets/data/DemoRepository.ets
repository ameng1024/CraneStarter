/**
 * 示例数据源：只服务能力页的演示，不参与真实业务。
 * 换成真接口时，把这里的方法改成调 HttpClient，页面和状态不用动。
 */

export class DemoItem {
  id: number;
  title: Resource;
  detail: Resource;

  constructor(id: number, title: Resource, detail: Resource) {
    this.id = id;
    this.title = title;
    this.detail = detail;
  }
}

class DemoSeed {
  title: Resource;
  detail: Resource;

  constructor(title: Resource, detail: Resource) {
    this.title = title;
    this.detail = detail;
  }
}

export class DemoRepository {
  private static seeds(): DemoSeed[] {
    return [
      new DemoSeed($r('app.string.demo_item_envelope_title'), $r('app.string.demo_item_envelope_detail')),
      new DemoSeed($r('app.string.demo_item_token_title'), $r('app.string.demo_item_token_detail')),
      new DemoSeed($r('app.string.demo_item_paging_title'), $r('app.string.demo_item_paging_detail')),
      new DemoSeed($r('app.string.demo_item_storage_title'), $r('app.string.demo_item_storage_detail')),
      new DemoSeed($r('app.string.demo_item_state_title'), $r('app.string.demo_item_state_detail')),
      new DemoSeed($r('app.string.demo_item_route_title'), $r('app.string.demo_item_route_detail')),
      new DemoSeed($r('app.string.demo_item_guard_title'), $r('app.string.demo_item_guard_detail')),
      new DemoSeed($r('app.string.demo_item_result_title'), $r('app.string.demo_item_result_detail')),
      new DemoSeed($r('app.string.demo_item_locale_title'), $r('app.string.demo_item_locale_detail'))
    ];
  }

  /** 模拟一次请求：700ms 延迟，可指定失败或空数据。 */
  static async fetchOverview(shouldFail: boolean, shouldBeEmpty: boolean): Promise<DemoItem[]> {
    await DemoRepository.sleep(700);
    if (shouldFail) {
      throw new Error('request failed');
    }
    if (shouldBeEmpty) {
      return [];
    }
    const seeds = DemoRepository.seeds();
    const result: DemoItem[] = [];
    for (let i = 0; i < 6 && i < seeds.length; i++) {
      result.push(new DemoItem(i + 1, seeds[i].title, seeds[i].detail));
    }
    return result;
  }

  /** 模拟分页接口：每页 20 条，第 5 页之后返回空表示到底；shouldFail 为真时直接抛错。 */
  static async loadPage(page: number, pageSize: number, shouldFail: boolean = false): Promise<DemoItem[]> {
    await DemoRepository.sleep(500);
    if (shouldFail) {
      throw new Error('load failed');
    }
    if (page > 4) {
      return [];
    }
    const seeds = DemoRepository.seeds();
    const start = (page - 1) * pageSize;
    const result: DemoItem[] = [];
    for (let i = start; i < start + pageSize; i++) {
      const seed = seeds[i % seeds.length];
      result.push(new DemoItem(i + 1, seed.title, seed.detail));
    }
    return result;
  }

  private static sleep(ms: number): Promise<void> {
    return new Promise<void>((resolve: () => void) => {
      setTimeout(() => {
        resolve();
      }, ms);
    });
  }
}
