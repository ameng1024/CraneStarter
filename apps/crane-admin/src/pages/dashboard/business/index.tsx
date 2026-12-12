import WorkQueue from './WorkQueue';
import {
  CrownOutlined,
  DollarOutlined,
  ReloadOutlined,
  RiseOutlined,
  TeamOutlined,
  ThunderboltOutlined,
  UserAddOutlined,
} from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { Column, Line } from '@ant-design/plots';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Button,
  Card,
  Col,
  Empty,
  Row,
  Space,
  Statistic,
  Table,
  Tag,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import dayjs from 'dayjs';
import { getDashboardOverview, type DashboardPlanMetric } from '@/services/crane/dashboard';

const { Text } = Typography;

const yuan = (cents: number) =>
  `¥${(cents / 100).toLocaleString('zh-CN', {
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  })}`;

const BusinessDashboard = () => {
  const overview = useQuery({
    queryKey: ['business-dashboard'],
    queryFn: getDashboardOverview,
    refetchInterval: 60_000,
  });

  const { data, isLoading, isFetching, refetch } = overview;
  const trend = (data?.trend ?? []).map((point) => ({
    date: dayjs(point.date).format('MM-DD'),
    newUsers: point.new_users,
    revenue: Number((point.revenue / 100).toFixed(2)),
    orders: point.paid_orders,
  }));

  const columnConfig = {
    data: trend,
    xField: 'date',
    yField: 'newUsers',
    height: 220,
    style: { fill: '#1677ff', radiusTopLeft: 4, radiusTopRight: 4 },
    axis: {
      x: { labelAutoRotate: false, labelAutoHide: true },
      y: { tickCount: 4 },
    },
    animate: false,
  };

  const lineConfig = {
    data: trend,
    xField: 'date',
    yField: 'revenue',
    height: 220,
    shapeField: 'smooth',
    style: { stroke: '#52c41a', lineWidth: 2 },
    axis: {
      x: { labelAutoRotate: false, labelAutoHide: true },
      y: { tickCount: 4, labelFormatter: (value: number) => `¥${value}` },
    },
    tooltip: {
      items: [{ channel: 'y', name: '净收入', valueFormatter: (value: number) => `¥${value}` }],
    },
    animate: false,
  };

  const planColumns: ColumnsType<DashboardPlanMetric> = [
    { title: '套餐', dataIndex: 'title', render: (value: string, record) => value || record.plan_key },
    { title: '订单', dataIndex: 'paid_orders', width: 100 },
    {
      title: '净收入',
      dataIndex: 'revenue',
      width: 140,
      render: (value: number) => <Text strong>{yuan(value)}</Text>,
    },
    {
      title: '占比',
      key: 'share',
      width: 140,
      render: (_, record) => {
        const total = data?.revenue.total ?? 0;
        if (!total) return '—';
        return (
          <Space>
            <Tag color="blue">
              {((record.revenue / total) * 100).toFixed(1)}%
            </Tag>
          </Space>
        );
      },
    },
  ];

  const client = useQueryClient();
  return (
    <PageContainer
      header={{
        title: '数据看板',
        subTitle: '付费指标按人民币净收入统计，退款计回原支付日。数据每分钟刷新',
      }}
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          loading={isFetching}
          onClick={() => {
            void refetch();
            for (const key of ['operations', 'deliveries', 'refunds']) {
              void client.invalidateQueries({ queryKey: [key, 'summary'] });
            }
          }}
        >
          刷新
        </Button>,
      ]}
    >
      <WorkQueue />
      <QueryState label="看板数据" query={overview}>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="总用户"
                value={data?.users.total ?? 0}
                prefix={<TeamOutlined />}
              />
              <Text type="secondary">今日新增 {data?.users.new_today ?? 0}</Text>
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="7 日新增"
                value={data?.users.new_7d ?? 0}
                prefix={<UserAddOutlined />}
              />
              <Text type="secondary">30 日 {data?.users.new_30d ?? 0}</Text>
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="当前在线"
                value={data?.online ?? '暂不可用'}
                prefix={<ThunderboltOutlined />}
              />
              <Text type="secondary">按客户端心跳实时统计</Text>
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="累计净收入"
                value={data ? yuan(data.revenue.total) : '—'}
                prefix={<DollarOutlined />}
              />
              <Text type="secondary">
                近 30 天 {data ? yuan(data.revenue.last_30d) : '—'}
              </Text>
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="付费用户"
                value={data?.revenue.paying_users ?? 0}
                prefix={<CrownOutlined />}
              />
              <Text type="secondary">
                订单 {data?.revenue.paid_orders ?? 0} 笔
              </Text>
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="付费转化率"
                value={data?.revenue.conversion_rate ?? 0}
                suffix="%"
                precision={2}
                prefix={<RiseOutlined />}
              />
              <Text type="secondary">付费用户 / 总用户</Text>
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="ARPPU"
                value={data?.revenue.arppu ?? 0}
                prefix="¥"
                precision={2}
              />
              <Text type="secondary">每付费用户平均净收入</Text>
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card variant="borderless" loading={isLoading}>
              <Statistic
                title="近 30 天订单"
                value={data?.revenue.orders_30d ?? 0}
                suffix="笔"
              />
              <Text type="secondary">
                {data ? dayjs(data.generated_at).format('HH:mm:ss 更新') : ''}
              </Text>
            </Card>
          </Col>
        </Row>

        {data && (
          <Card variant="borderless" title="各币种累计收款" style={{ marginBottom: 16 }}>
            {data.revenue.currencies?.map(({ currency, gross, refunded, net }) => (
              <div key={currency}>
                {currency}　收款 {(gross / 100).toFixed(2)}　退款 {(refunded / 100).toFixed(2)}　净收入{' '}
                {(net / 100).toFixed(2)}
              </div>
            ))}
            <Text type="secondary">积分兑换 {data.revenue.points_orders ?? '—'} 笔，单独统计</Text>
          </Card>
        )}

        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col xs={24} lg={12}>
            <Card variant="borderless" title="近 14 天新增用户">
              {trend.length ? <Column {...(columnConfig as any)} /> : <Empty description="暂无数据" />}
            </Card>
          </Col>
          <Col xs={24} lg={12}>
            <Card variant="borderless" title="近 14 天净收入（元）">
              {trend.length ? <Line {...(lineConfig as any)} /> : <Empty description="暂无数据" />}
            </Card>
          </Col>
        </Row>

        <Card variant="borderless" title="套餐净收入分布（累计）">
          <Table<DashboardPlanMetric>
            rowKey="plan_key"
            size="middle"
            loading={isLoading}
            columns={planColumns}
            dataSource={data?.plans ?? []}
            pagination={false}
            locale={{ emptyText: <Empty description="还没有已支付订单" /> }}
          />
        </Card>
      </QueryState>
    </PageContainer>
  );
};

export default BusinessDashboard;
