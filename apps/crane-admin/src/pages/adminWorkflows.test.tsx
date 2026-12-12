import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { App, ConfigProvider } from 'antd';
import type { ReactNode } from 'react';
import { beforeEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-react';
import { api } from '@/services/crane/http';
import Feedback from './feedback';
import Messages from './messages';
import Reconcile from './membership/reconcile';
import Orders from './membership/orders';
import Plans from './membership/plans';
import Points from './membership/points';
import Refunds from './membership/refunds';
import Users from './membership/users';
import Versions from './system/app-version';

vi.mock('@/services/crane/http', () => ({
  api: vi.fn(),
  resolveAssetUrl: (url: string) => url,
}));
vi.mock('@umijs/max', () => ({
  useIntl: () => ({
    formatMessage: ({ defaultMessage }: { defaultMessage: string }) =>
      defaultMessage,
  }),
  useSearchParams: () => [new URLSearchParams(), vi.fn()],
  Link: ({ children }: { children: ReactNode }) => <span>{children}</span>,
}));
vi.mock('@ant-design/pro-components', () => ({
  PageContainer: ({
    children,
    extra,
  }: {
    children: ReactNode;
    extra?: ReactNode;
  }) => (
    <main>
      {extra}
      {children}
    </main>
  ),
}));

const request = vi.mocked(api);
beforeEach(() => {
  request.mockReset();
  request.mockResolvedValue({ list: [], page: 1, total: 0 });
});

async function mount(view: ReactNode) {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false, refetchOnWindowFocus: false, gcTime: 0 },
    },
  });
  await render(
    <ConfigProvider theme={{ token: { motion: false } }}>
      <App>
        <QueryClientProvider client={client}>{view}</QueryClientProvider>
      </App>
    </ConfigProvider>,
  );
  return client;
}

const button = (name: string | RegExp) => page.getByRole('button', { name });
const text = (label: string) => page.getByText(label, { exact: true });
const offline = () => Promise.reject(new Error('测试服务不可用'));

it('版本策略请求失败时禁止用默认配置覆盖，重试后读取真实版本', async () => {
  request.mockRejectedValueOnce(new Error('策略读取失败')).mockResolvedValue({
    list: [{ platform: 'ios', min_version: '2.3.0', enabled: true }],
  });
  await mount(<Versions />);
  await expect.element(text('版本策略加载失败')).toBeVisible();
  await expect.element(button('保存配置')).not.toBeInTheDocument();
  await button(/重\s*试/).click();
  await expect
    .element(page.getByLabelText('最低支持版本'))
    .toHaveValue('2.3.0');
});

it('已停用的版本策略不显示为已是最新版，输入变化时清除旧结论', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/check')
      ? {
          configured: true,
          enabled: false,
          platform: 'ios',
          current_version: '1.0.0',
          latest_version: '2.0.0',
        }
      : { list: [] },
  );
  await mount(<Versions />);
  await button('检查版本').click();
  await expect.element(text('该平台的更新策略已停用')).toBeVisible();
  await page.getByPlaceholder('例如 1.2.0').last().fill('2.0.0');
  await expect.element(text('该平台的更新策略已停用')).not.toBeInTheDocument();
});

it('订单统计读取失败时仍能查看订单列表，且不会显示虚构的零收入', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/stats') ? offline() : { list: [], total: 0 },
  );
  await mount(<Orders />);
  await expect.element(text('订单统计加载失败')).toBeVisible();
  await expect.element(text('人民币净收入')).not.toBeInTheDocument();
  await expect.element(text('暂无订单')).toBeVisible();
});

it('退款列表读取失败时不显示空账单，也不影响已返回的统计', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/summary')
      ? { pending_count: 5, refunded_amount: 1200, refunded_count: 1 }
      : offline(),
  );
  await mount(<Refunds />);
  await expect.element(text('退款工单加载失败')).toBeVisible();
  await expect.element(text('还没有退款单')).not.toBeInTheDocument();
  await expect.element(text('待渠道退款')).toBeVisible();
});

it('积分规则加载失败时不会渲染可保存的空表单', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/rule') ? offline() : { list: [], total: 0 },
  );
  await mount(<Points />);
  await text('规则配置').click();
  await expect.element(text('积分规则加载失败')).toBeVisible();
  await expect.element(button('保存规则')).not.toBeInTheDocument();
});

it('修改查询对象后不能继续给旧用户发放权益', async () => {
  await mount(<Users />);
  const field = page.getByPlaceholder('或直接粘贴用户 ID');
  await field.fill('reader-a');
  await button(/查\s*询/).click();
  await expect.element(text('当前用户')).toBeVisible();
  await expect.element(button('发放权益')).toBeEnabled();
  await field.fill('reader-b');
  await expect.element(button('发放权益')).toBeDisabled();
  await expect.element(text('当前用户')).not.toBeInTheDocument();
});

it('新建套餐时标明永久有效的天数边界，并检查已选渠道的商品 ID', async () => {
  await mount(<Plans />);
  await button(/新建套餐/).click();
  await expect.element(page.getByText(/9999.*永久/)).toBeVisible();
  await page.getByLabelText('套餐标识').fill('Bad key');
  await button(/OK|确\s*定/).click();
  await expect.element(page.getByText(/套餐标识须/)).toBeVisible();
  await expect.element(text('请填写 Apple 商品 ID')).toBeVisible();
  expect(
    request.mock.calls.some(([, options]) => options?.method === 'POST'),
  ).toBe(false);
});

it('退款按原币展示，未知币种和旧服务响应不会误标为人民币', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/summary')
      ? {
          pending_count: 0,
          refunded_count: 3,
          refunded_amount: 1200,
          refunded_by_currency: { CNY: 1200, USD: 399, '': 44 },
        }
      : {
          total: 2,
          list: [
            {
              id: 1,
              user_id: 'a',
              currency: 'USD',
              channel: 'apple',
              amount: 110,
              refund_no: 'rf1',
              order_no: 'm1',
              status: 'pending',
            },
            {
              id: 2,
              user_id: 'a',
              channel: 'apple',
              amount: 210,
              refund_no: 'rf2',
              order_no: 'm2',
              status: 'pending',
            },
          ],
        },
  );
  await mount(<Refunds />);
  for (const label of [
    '¥12.00',
    'USD 3.99',
    '币种待核对 0.44',
    'USD 1.10',
    '币种待核对 2.10',
  ]) {
    await expect.element(text(label)).toBeVisible();
  }
  await expect.element(text('¥1.10')).not.toBeInTheDocument();
});

it('刷新失败保留最近一次成功结果，并明确标注过期', async () => {
  let fail = false;
  request.mockImplementation(async (url) => {
    if (!url.endsWith('/summary')) return { list: [], total: 0 };
    if (fail) throw new Error('统计暂不可用');
    return {
      pending_count: 1,
      refunded_count: 1,
      refunded_by_currency: { EUR: 2000 },
    };
  });
  const client = await mount(<Refunds />);
  await expect.element(text('EUR 20.00')).toBeVisible();
  fail = true;
  await client.invalidateQueries({ queryKey: ['refunds', 'summary'] });
  await expect
    .element(text('退款统计刷新失败，当前显示上次结果'))
    .toBeVisible();
  await expect.element(text('EUR 20.00')).toBeVisible();
  fail = false;
  await button(/重\s*试/).click();
  await expect
    .element(text('退款统计刷新失败，当前显示上次结果'))
    .not.toBeInTheDocument();
});

it('工单详情读取失败时拦下处理操作，允许重试', async () => {
  const ticket = {
    id: 'ticket1',
    content: '建议增加离线下载功能',
    kind: '功能建议',
    source: 'android',
    status: 'pending',
    images: [],
  };
  let fail = true;
  request.mockImplementation(async (url) =>
    url.endsWith('/ticket1')
      ? fail
        ? offline()
        : ticket
      : { list: [ticket], total: 1, pending_count: 1, done_count: 0 },
  );
  await mount(<Feedback />);
  await text(ticket.content).click();
  await expect.element(text('反馈详情加载失败')).toBeVisible();
  await expect.element(button('标记已处理')).toBeDisabled();
  fail = false;
  await button(/重\s*试/).click();
  await expect.element(button('标记已处理')).toBeEnabled();
  expect(request.mock.calls.some(([, opt]) => opt?.method === 'PATCH')).toBe(
    false,
  );
});

it('积分调整必须是非零且有原因的变动', async () => {
  await mount(<Points />);
  await button(/发放 \/ 扣减积分/).click();
  await page.getByPlaceholder('用户 UUID').fill('reader');
  await page.getByPlaceholder('例如 500 或 -200').fill('0');
  await page.getByPlaceholder('活动补偿 / 客诉补偿 / 数据修正').fill('   ');
  await button(/提\s*交/).click();
  await expect.element(text('变动数量不能为 0')).toBeVisible();
  await expect.element(text('请填写调整原因')).toBeVisible();
  expect(request.mock.calls.some(([url]) => url.endsWith('/adjust'))).toBe(
    false,
  );
});

it('空账单不可导入，换成有效文件后才开放导入', async () => {
  await mount(<Reconcile />);
  const upload = document.querySelector('input[type="file"]');
  if (!upload) throw new Error('缺少文件选择控件');
  const input = page.elementLocator(upload);
  await input.upload(new File([], 'empty.csv', { type: 'text/csv' }));
  await expect
    .element(text('请选择非空的 CSV 或 TXT 文件，文件大小不能超过 8 MiB'))
    .toBeVisible();
  await expect.element(button('导入并比对')).toBeDisabled();
  await input.upload(
    new File(['order,amount'], 'bill.csv', { type: 'text/csv' }),
  );
  await expect.element(button('导入并比对')).toBeEnabled();
});

it('消息投递列表缺省时仍可查看已发布的站内信', async () => {
  request.mockResolvedValue({
    items: [
      {
        id: 'm-1',
        kind: 'message',
        title: '更新提醒',
        content: '请更新客户端',
        recipient_count: 1,
        read_count: 0,
      },
    ],
    total: 1,
  });
  await mount(<Messages />);
  await expect.element(text('更新提醒')).toBeVisible();
  await expect.element(text('仅站内信')).toBeVisible();
  await button(/查\s*看/).click();
  await expect.element(text('请更新客户端')).toBeVisible();
});

it('积分兑换可以作为订单列表独立筛选条件', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/stats')
      ? { paid_orders: 0, revenue: 0, active_members: 0, refunded: 0 }
      : { list: [], total: 0 },
  );
  await mount(<Orders />);
  await page.getByRole('combobox', { name: '订单渠道' }).click();
  await text('积分支付').last().click();
  await vi.waitFor(() =>
    expect(
      request.mock.calls.some(
        ([url, opt]) =>
          url.endsWith('/orders') && opt?.params?.channel === 'points',
      ),
    ).toBe(true),
  );
});

it('版本校验期间切换平台，晚到的旧结果不替换新平台提示', async () => {
  const result = Promise.withResolvers<{
    configured: boolean;
    enabled: boolean;
    force_update: boolean;
    min_version: string;
  }>();
  request.mockImplementation(async (url) =>
    url.endsWith('/check') ? result.promise : { list: [] },
  );
  await mount(<Versions />);
  await button('检查版本').click();
  await vi.waitFor(() =>
    expect(request.mock.calls.some(([url]) => url.endsWith('/check'))).toBe(
      true,
    ),
  );
  await page.getByRole('tab', { name: /Android/ }).click();
  result.resolve({
    configured: true,
    enabled: true,
    force_update: true,
    min_version: '3.0.0',
  });
  await expect.element(text('Android 版本策略')).toBeVisible();
  await expect
    .element(text('需要强制更新，最低支持 3.0.0'))
    .not.toBeInTheDocument();
});

it('版本策略刷新失败时保留旧配置供查看，恢复前不能提交', async () => {
  request.mockResolvedValue({
    list: [{ platform: 'ios', min_version: '3.0.0' }],
  });
  const client = await mount(<Versions />);
  await expect.element(button('保存配置')).toBeEnabled();
  request.mockRejectedValueOnce(new Error('版本读取失败'));
  await client.invalidateQueries({ queryKey: ['app-version-policies'] });
  await expect
    .element(text('版本策略刷新失败，当前显示上次结果'))
    .toBeVisible();
  await expect
    .element(page.getByLabelText('最低支持版本'))
    .toHaveValue('3.0.0');
  await expect.element(button('保存配置')).toBeDisabled();
  await button(/重\s*试/).click();
  await expect.element(button('保存配置')).toBeEnabled();
});

it('积分规则后台刷新时保护未提交的输入，明确确认后才能加载新配置', async () => {
  let earn = 3;
  request.mockImplementation(async (url) =>
    url.endsWith('/rule')
      ? {
          enabled: true,
          earn_per_yuan: earn,
          redeem_per_yuan: 20,
          min_redeem: 10,
        }
      : { list: [], total: 0 },
  );
  const client = await mount(<Points />);
  await text('规则配置').click();
  const field = page.getByLabelText('每消费 1 元返积分');
  await expect.element(field).toHaveValue('3');
  await field.fill('42');
  earn = 5;
  await client.invalidateQueries({ queryKey: ['points', 'rule'] });
  await expect.element(text('积分规则已更新，请核对后重新编辑')).toBeVisible();
  await expect.element(field).toHaveValue('42');
  await expect.element(button('保存规则')).toBeDisabled();
  await button('放弃修改并加载最新规则').click();
  await expect.element(field).toHaveValue('5');
  await expect.element(button('保存规则')).toBeEnabled();
});

it('版本策略在相同时间戳内更新也会保留草稿，确认加载后才采用新值', async () => {
  let min = '2.0.0';
  request.mockImplementation(async () => ({
    list: [
      { platform: 'ios', min_version: min, updated_at: '2026-12-13 10:00:00' },
    ],
  }));
  const client = await mount(<Versions />);
  const field = page.getByLabelText('最低支持版本');
  await expect.element(field).toHaveValue('2.0.0');
  await field.fill('2.1.0');
  min = '3.0.0';
  await client.invalidateQueries({ queryKey: ['app-version-policies'] });
  await expect.element(button('保存配置')).toBeDisabled();
  await expect.element(field).toHaveValue('2.1.0');
  await button('放弃修改并加载最新策略').click();
  await expect.element(field).toHaveValue('3.0.0');
  await expect.element(button('保存配置')).toBeEnabled();
});
