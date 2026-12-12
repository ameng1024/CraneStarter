import { useQuery } from '@tanstack/react-query';
import { Link, useAccess } from '@umijs/max';
import { Card, Space, Tag } from 'antd';
import { workSummary } from '@/components/FeedbackBadge';
import { api } from '@/services/crane/http';
import { getRefundSummary } from '@/pages/membership/service';

export default function WorkQueue() {
  const access = useAccess();
  const ops = useQuery({ ...workSummary, enabled: !!access.canSettings });
  const delivery = useQuery({
    queryKey: ['deliveries', 'summary'],
    enabled: !!access.canMessages,
    queryFn: () =>
      api<{ unverified: number }>('/api/v1/system/messages/deliveries/summary'),
    refetchInterval: 30_000,
  });
  const refunds = useQuery({
    queryKey: ['refunds', 'summary'],
    enabled: !!access.canRefund,
    queryFn: getRefundSummary,
    refetchInterval: 30_000,
  });
  const entries = [
    ...(access.canSettings
      ? [
          {
            label: '待客服回复',
            to: '/users/feedback?queue=staff',
            count: ops.data?.waiting_staff,
            query: ops,
          },
          {
            label: '未恢复告警',
            to: '/system/alerts',
            count: ops.data?.active_alerts,
            query: ops,
          },
          {
            label: '失败或中断的任务',
            to: '/system/jobs?failed=1',
            count: ops.data?.failed_jobs,
            query: ops,
          },
        ]
      : []),
    ...(access.canMessages
      ? [
          {
            label: '待核对投递',
            to: '/users/messages?review=1',
            count: delivery.data?.unverified,
            query: delivery,
          },
        ]
      : []),
    ...(access.canRefund
      ? [
          {
            label: '待处理退款',
            to: '/membership/refunds?pending=1',
            count: refunds.data?.pending_count,
            query: refunds,
          },
        ]
      : []),
  ];
  if (!entries.length) return null;
  return (
    <Card title="待办事项" size="small" style={{ marginBottom: 16 }}>
      <Space size="large" wrap>
        {entries.map(({ label, to, count, query }) => (
          <Link key={to} to={to}>
            {label}{' '}
            <Tag color={query.isError ? 'red' : count ? 'orange' : undefined}>
              {query.isError
                ? '读取失败'
                : query.isPending
                  ? '加载中'
                  : (count ?? '—')}
            </Tag>
          </Link>
        ))}
      </Space>
    </Card>
  );
}
