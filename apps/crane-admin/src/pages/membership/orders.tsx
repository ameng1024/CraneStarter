import { IdcardOutlined, ReloadOutlined } from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useQuery } from '@tanstack/react-query';
import {
  Button,
  Card,
  Col,
  Empty,
  Input,
  Row,
  Select,
  Space,
  Statistic,
  Table,
  type TableColumnsType,
  Tag,
  Typography,
} from 'antd';
import { Link, useSearchParams } from '@umijs/max';
import dayjs from 'dayjs';
import { useState } from 'react';
import {
  channelLabels,
  getStats,
  listOrders,
  type Order,
  orderStatusLabels,
  yuan,
} from './service';

const statusColors: Record<string, string> = {
  paid: 'green',
  pending: 'gold',
  partially_refunded: 'orange',
  refunded: 'red',
  canceled: 'default',
  expired: 'default',
};

function orderMoney(value: number, currency: string) {
  return currency && currency !== 'CNY' ? `${currency} ${(value / 100).toFixed(2)}` : yuan(value);
}

const monoFont = 'ui-monospace, SFMono-Regular, Menlo, monospace';

// UUID 太长会挤掉别的列，列表里只露头尾，完整值放 tooltip 和复制
function shortUUID(value: string) {
  return value.length > 14 ? `${value.slice(0, 8)}…${value.slice(-4)}` : value;
}

export default function MembershipOrdersPage() {
  const [searchParams, setSearchParams] = useSearchParams();
  const userId = searchParams.get('user_id') ?? '';
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<string | undefined>();
  const [channel, setChannel] = useState<string | undefined>();
  const [orderNo, setOrderNo] = useState('');

  const ordersQuery = useQuery({
    queryKey: ['membership', 'orders', page, status, channel, orderNo, userId],
    queryFn: () =>
      listOrders({
        page,
        page_size: 20,
        status,
        channel,
        order_no: orderNo.trim() || undefined,
        user_id: userId || undefined,
      }),
  });

  const statsQuery = useQuery({ queryKey: ['membership', 'stats'], queryFn: getStats });
  const stats = statsQuery.data;

  const columns: TableColumnsType<Order> = [
    {
      title: '订单号',
      dataIndex: 'order_no',
      width: 210,
      render: (_, order) => (
        <Space orientation="vertical" size={0}>
          <Typography.Text
            copyable={{ text: order.order_no }}
            style={{ fontFamily: monoFont, whiteSpace: 'nowrap', fontSize: 13 }}
          >
            {order.order_no}
          </Typography.Text>
          <Typography.Text type="secondary" style={{ fontSize: 12 }} ellipsis={{ tooltip: order.title }}>
            {order.title}
          </Typography.Text>
        </Space>
      ),
    },
    {
      title: '用户',
      dataIndex: 'user_id',
      width: 140,
      render: (value: string) => (
        <Space size={4}>
          <Typography.Text
            title={value}
            style={{ fontSize: 12, fontFamily: monoFont, whiteSpace: 'nowrap' }}
          >
            {shortUUID(value)}
          </Typography.Text>
          <Link
            to={`/membership/users?user_id=${encodeURIComponent(value)}`}
            title="查看该用户权益"
          >
            <IdcardOutlined />
          </Link>
        </Space>
      ),
    },
    {
      title: '渠道',
      dataIndex: 'channel',
      width: 92,
      render: (value: string) => (
        <span style={{ whiteSpace: 'nowrap' }}>{channelLabels[value] ?? value}</span>
      ),
    },
    {
      title: '金额',
      dataIndex: 'amount',
      width: 96,
      align: 'right',
      render: (value: number, order) =>
        order.channel === 'points' ? (
          <Typography.Text strong>{order.points_cost} 积分</Typography.Text>
        ) : (
          <Space size={2} orientation="vertical" style={{ alignItems: 'flex-end' }}>
            <span>{orderMoney(value, order.currency)}</span>
            {order.refunded_amount ? (
              <Typography.Text type="secondary" style={{ fontSize: 11 }}>
                已退 {orderMoney(order.refunded_amount, order.currency)}
              </Typography.Text>
            ) : null}
          </Space>
        ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 84,
      render: (value: string, order) => (
        <>
          <Tag color={statusColors[value]}>{orderStatusLabels[value] ?? value}</Tag>
          {order.review_reason && (
            <Typography.Text type="warning" title={order.review_reason}>待复核</Typography.Text>
          )}
        </>
      ),
    },
    {
      title: '渠道交易号',
      dataIndex: 'channel_trade_no',
      width: 150,
      render: (value: string) =>
        value ? (
          <Typography.Text
            copyable={{ text: value }}
            ellipsis={{ tooltip: value }}
            style={{ fontSize: 12, fontFamily: monoFont }}
          >
            {value}
          </Typography.Text>
        ) : (
          <Typography.Text type="secondary">-</Typography.Text>
        ),
    },
    {
      title: '时间',
      dataIndex: 'created_at',
      width: 115,
      render: (value: string) => dayjs(value).format('MM-DD HH:mm'),
    },
  ];

  return (
    <PageContainer
      title="会员订单"
      subTitle="订单与渠道流水一一对应，回调重复不会重复发货"
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          onClick={() => {
            void ordersQuery.refetch();
            void statsQuery.refetch();
          }}
        >
          刷新
        </Button>,
      ]}
    >
      <QueryState label="订单统计" query={statsQuery}>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col xs={12} md={6}>
            <Card>
              <Statistic title="累计支付订单" value={stats?.paid_orders ?? 0} />
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card>
              <Statistic
                title="人民币净收入"
                value={stats ? stats.revenue / 100 : 0}
                precision={2}
                prefix="¥"
              />
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card>
              <Statistic title="有效会员" value={stats?.active_members ?? 0} />
            </Card>
          </Col>
          <Col xs={12} md={6}>
            <Card>
              <Statistic title="退款订单" value={stats?.refunded ?? 0} />
            </Card>
          </Col>
        </Row>
      </QueryState>

      <Card>
        <Space wrap style={{ marginBottom: 16 }}>
          {userId ? (
            <Tag
              closable
              color="blue"
              onClose={() => {
                const next = new URLSearchParams(searchParams);
                next.delete('user_id');
                setSearchParams(next);
                setPage(1);
              }}
            >
              仅看用户 {shortUUID(userId)}
            </Tag>
          ) : null}
          <Input
            allowClear
            placeholder="订单号"
            style={{ width: 220 }}
            value={orderNo}
            onChange={(event) => {
              setOrderNo(event.target.value);
              setPage(1);
            }}
          />
          <Select
            allowClear
            placeholder="状态"
            style={{ width: 140 }}
            value={status}
            onChange={(value) => {
              setStatus(value);
              setPage(1);
            }}
            options={Object.entries(orderStatusLabels).map(([value, label]) => ({
              value,
              label,
            }))}
          />
          <Select
            allowClear
            placeholder="渠道"
            aria-label="订单渠道"
            style={{ width: 160 }}
            value={channel}
            onChange={(value) => {
              setChannel(value);
              setPage(1);
            }}
            options={['wechat', 'alipay', 'apple', 'points'].map((value) => ({
              value,
              label: channelLabels[value],
            }))}
          />
        </Space>

        <QueryState label="订单列表" query={ordersQuery}>
          <Table
            rowKey="id"
            loading={ordersQuery.isLoading}
            columns={columns}
            dataSource={ordersQuery.data?.list ?? []}
            tableLayout="fixed"
            scroll={{ x: 869 }}
            locale={{ emptyText: <Empty description="暂无订单" image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
            pagination={{
              current: page,
              pageSize: 20,
              total: ordersQuery.data?.total ?? 0,
              onChange: setPage,
              showSizeChanger: false,
            }}
          />
        </QueryState>
      </Card>
    </PageContainer>
  );
}
