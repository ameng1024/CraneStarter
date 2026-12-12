import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { App, ConfigProvider } from 'antd';
import type { ReactNode } from 'react';
import { beforeEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-react';
import { api } from '@/services/crane/http';
import Feedback from './feedback';
import WorkQueue from './dashboard/business/WorkQueue';
import FeedbackBadge from '@/components/FeedbackBadge';
import Messages from './messages';
import Alerts from './system/operations/Alerts';
import Jobs from './system/operations/Jobs';

vi.mock('@/services/crane/http', () => ({
  api: vi.fn(),
  resolveAssetUrl: (url: string) => url,
}));
vi.mock('@umijs/max', () => ({
  useAccess: () => ({ canSettings: true, canRefund: true, canMessages: true }),
  Link: ({ children, to }: { children: ReactNode; to: string }) => (
    <a href={to}>{children}</a>
  ),
  useIntl: () => ({ formatMessage: () => '消息中心' }),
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
});
async function show(view: ReactNode) {
  const client = new QueryClient({
    defaultOptions: {
      queries: { retry: false, gcTime: 0, refetchOnWindowFocus: false },
    },
  });
  await render(
    <ConfigProvider theme={{ token: { motion: false } }}>
      <App>
        <QueryClientProvider client={client}>{view}</QueryClientProvider>
      </App>
    </ConfigProvider>,
  );
}
const button = (name: string | RegExp) => page.getByRole('button', { name });
it('运行中禁止重复执行，可以暂停后续调度', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/jobs')
      ? [
          {
            key: 'orders',
            name: '关闭超时订单',
            enabled: true,
            minutes: 1,
            retries: 1,
            status: 'running',
          },
        ]
      : [],
  );
  await show(<Jobs />);
  await expect.element(button('立即执行')).toBeDisabled();
  await button(/设\s*置/).click();
  await page.getByRole('dialog').getByRole('switch').click();
  await button('保存设置').click();
  await expect
    .poll(() => request.mock.calls)
    .toContainEqual([
      '/api/v1/system/operations/jobs/orders',
      { method: 'PUT', data: { enabled: false, minutes: 1, retries: 1 } },
    ]);
});
it('告警页面展示未恢复数量，无法发送邮件时明确提示', async () => {
  request.mockResolvedValue({
    policy: {
      cpu: 95,
      memory: 90,
      disk: 80,
      samples: 3,
      email: 'ops@example.test',
    },
    mail_enabled: false,
    events: [{ id: 1, detail: '任务执行失败', delivery: 'disabled' }],
  });
  await show(<Alerts />);
  await expect.element(page.getByText('未恢复 1')).toBeVisible();
  await expect.element(page.getByText(/SMTP 未配置/)).toBeVisible();
  await button('告警设置').click();
  await expect
    .element(page.getByLabelText('接收邮箱'))
    .toHaveValue('ops@example.test');
});
it('工单自动发送模板不能删除，可以切换查看外部投递', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/templates')
      ? [{ id: 'ticket-reply', name: '工单回复提醒' }]
      : url.endsWith('/deliveries')
        ? {
            items: [
              {
                title: '外部提醒测试',
                channel: 'sms',
                status: 'failed',
                user_id: 'u',
                message_id: 'm',
              },
            ],
            total: 1,
            counts: [],
          }
        : { items: [], total: 0 },
  );
  await show(<Messages />);
  await page.getByRole('tab', { name: '消息模板' }).click();
  await expect.element(page.getByText('工单自动发送')).toBeVisible();
  await expect.element(button(/删\s*除/)).not.toBeInTheDocument();
  await page.getByRole('tab', { name: '短信与邮件' }).click();
  await expect.element(page.getByText('外部提醒测试')).toBeVisible();
});
it('工单回复与内部备注分开，未发出的内容阻止结单', async () => {
  const ticket = {
    id: 't',
    kind: '功能建议',
    content: '反馈工单测试文本',
    user_id: 'u',
    user_name: '用户',
    images: [],
    status: 'pending',
    source: 'android',
  };
  request.mockImplementation(async (url) =>
    url.endsWith('/replies')
      ? []
      : url.endsWith('/t')
        ? ticket
        : { list: [ticket], total: 1 },
  );
  await show(<Feedback />);
  await page.getByText(ticket.content).click();
  await page.getByPlaceholder('公开回复，用户可见').fill('客服回复');
  await expect.element(button('标记已处理')).toBeDisabled();
  await button('发送回复').click();
  await expect
    .poll(() => request.mock.calls)
    .toContainEqual([
      '/api/v1/system/feedbacks/t/replies',
      { method: 'POST', data: { content: '客服回复' } },
    ]);
  await expect.element(button('标记已处理')).toBeEnabled();
});

it('待办与菜单共享待回复数，失败项不显示零，链接保留筛选条件', async () => {
  request.mockImplementation(async (url) => {
    if (url.endsWith('/operations/summary'))
      return { waiting_staff: 6, active_alerts: 2, failed_jobs: 1 };
    if (url.endsWith('/deliveries/summary')) return { unverified: 3 };
    throw new Error('退款服务未就绪');
  });
  await show(
    <>
      <FeedbackBadge />
      <WorkQueue />
    </>,
  );
  await expect
    .element(page.getByRole('link', { name: /待客服回复\s*6/ }))
    .toHaveAttribute('href', '/users/feedback?queue=staff');
  await expect
    .element(page.getByRole('link', { name: /待核对投递\s*3/ }))
    .toHaveAttribute('href', '/users/messages?review=1');
  await expect
    .element(page.getByRole('link', { name: /待处理退款.*读取失败/ }))
    .toBeVisible();
  expect(
    request.mock.calls.filter(([url]) => url.endsWith('/operations/summary')),
  ).toHaveLength(1);
});
it('告警测试使用保存的接收地址，点击确认后才发出请求', async () => {
  request.mockResolvedValue({
    policy: {
      email: 'ops@example.test',
      cpu: 80,
      memory: 80,
      disk: 80,
      samples: 3,
    },
    mail_enabled: true,
    events: [],
  });
  await show(<Alerts />);
  await button('发送测试邮件').click();
  await expect.element(page.getByText(/向已保存的邮箱/)).toBeVisible();
  expect(request.mock.calls.some(([url]) => url.endsWith('/test'))).toBe(false);
  await button(/OK|确\s*定/).click();
  await expect
    .poll(() => request.mock.calls)
    .toContainEqual([
      '/api/v1/system/operations/alerts/test',
      { method: 'POST' },
    ]);
});
it('任务执行统计排除未完成记录，暂停任务不展示下一次时间', async () => {
  request.mockImplementation(async (url) =>
    url.endsWith('/jobs')
      ? [
          {
            key: 'demo',
            name: '演示任务',
            enabled: false,
            minutes: 10,
            finished_24h: 9,
            failed_24h: 2,
            interrupted_24h: 1,
            next_run: '2026-12-10T00:00:00Z',
          },
        ]
      : [],
  );
  await show(<Jobs />);
  await expect
    .element(page.getByText('6 / 2 / 1', { exact: true }).first())
    .toBeVisible();
  await expect.element(page.getByText('等待调度')).not.toBeInTheDocument();
});
it('失败投递核对保留渠道状态，只提交核对结果', async () => {
  let checked = false;
  request.mockImplementation(async (url) => {
    if (url.endsWith('/verify')) {
      checked = true;
      return null;
    }
    if (url.endsWith('/deliveries'))
      return {
        items: [
          {
            message_id: 'm',
            user_id: 'u',
            title: '测试通知',
            channel: 'sms',
            status: 'unknown',
            reason: '请核对回执',
            verification: checked ? 'received' : '',
          },
        ],
        total: 1,
        counts: [],
      };
    return { items: [], total: 0 };
  });
  await show(<Messages />);
  await page.getByRole('tab', { name: '短信与邮件' }).click();
  await expect.element(page.getByText('请核对回执')).toBeVisible();
  await button('已送达').click();
  await button(/OK|确\s*定/).click();
  await expect
    .poll(() =>
      request.mock.calls.filter(([, options]) => options?.method === 'POST'),
    )
    .toEqual([
      [
        '/api/v1/system/messages/deliveries/verify',
        {
          method: 'POST',
          data: {
            message_id: 'm',
            user_id: 'u',
            channel: 'sms',
            result: 'received',
          },
        },
      ],
    ]);
  await expect.element(button('未送达')).not.toBeInTheDocument();
  await expect
    .element(page.getByText('待确认', { exact: true }).first())
    .toBeVisible();
});

it('结单带上客服实际看到的最后一条回复，有新追问时保留备注并刷新会话', async () => {
  const ticket = {
    id: 'qa',
    kind: '功能建议',
    content: '工单版本校验',
    user_id: 'user',
    status: 'pending',
    images: [],
    waiting_user: false,
  };
  let updated = false;
  request.mockImplementation(async (url, options) => {
    if (options?.method === 'PATCH') {
      updated = true;
      throw new Error('工单有新回复，请核对后再结单');
    }
    if (url.endsWith('/replies'))
      return [
        {
          id: updated ? 8 : 7,
          staff: false,
          content: updated ? '还有一个问题' : '补充说明',
        },
      ];
    if (url.endsWith('/qa')) return ticket;
    return {
      list: [ticket],
      total: 1,
      pending_count: 1,
      done_count: 0,
      waiting_staff: 1,
    };
  });
  await show(<Feedback />);
  await page.getByText(ticket.content).click();
  await expect
    .element(page.getByText('补充说明', { exact: true }))
    .toBeVisible();
  const note = page.getByPlaceholder('记录处理结论，便于后续追溯');
  await note.fill('等待确认');
  await button('标记已处理').click();
  await expect.element(page.getByText('还有一个问题')).toBeVisible();
  await expect.element(note).toHaveValue('等待确认');
  expect(
    request.mock.calls.find(([, options]) => options?.method === 'PATCH')?.[1]
      ?.data,
  ).toEqual({ status: 'done', last_reply_id: 7, admin_note: '等待确认' });
});
