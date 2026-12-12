import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { App, ConfigProvider } from 'antd';
import type { ReactNode } from 'react';
import { beforeEach, expect, it, vi } from 'vitest';
import { page } from 'vitest/browser';
import { render } from 'vitest-browser-react';
import { api } from '@/services/crane/http';
import Feedback from './feedback';
import Messages from './messages';
import Alerts from './system/operations/Alerts';
import Jobs from './system/operations/Jobs';

vi.mock('@/services/crane/http', () => ({
  api: vi.fn(),
  resolveAssetUrl: (url: string) => url,
}));
vi.mock('@umijs/max', () => ({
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
