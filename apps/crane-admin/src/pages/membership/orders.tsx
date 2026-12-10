import { ReloadOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useQuery } from '@tanstack/react-query';
import {
  Button,
  Card,
  Col,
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
  refunded: 'red',
  canceled: 'default',
  expired: 'default',
};

export default function MembershipOrdersPage() {
  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<string | undefined>();
  const [channel, setChannel] = useState<string | undefined>();
  const [orderNo, setOrderNo] = useState('');

  const ordersQuery = useQuery({
    queryKey: ['membership', 'orders', page, status, channel, orderNo],
    queryFn: () =>
      listOrders({
        page,
        page_size: 20,
        status,
        channel,
        order_no: orderNo.trim() || undefined,
      }),
  });

  const statsQuery = useQuery({ queryKey: ['membership', 'stats'], queryFn: getStats });
  const stats = statsQuery.data;

  const columns: TableColumnsType<Order> = [
    {
      title: '订单号',
      dataIndex: 'order_no',
      width: 230,
      render: (_, order) => (
        <Space direction="vertical" size={0}>
          <Typography.Text copyable>{order.order_no}</Typography.Text>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {order.title}
          </Typography.Text>
        </Space>
      ),
    },
    {
      title: '用户',
      dataIndex: 'user_id',
      width: 300,
      render: (value: string) => (
        <Typography.Text
          copyable={{ text: value }}
          ellipsis={{ tooltip: value }}
          style={{ fontSize: 12 }}
        >
          {value}
        </Typography.Text>
      ),
    },
    {
      title: '渠道',
      dataIndex: 'channel',
      width: 110,
      render: (value: string) => channelLabels[value] ?? value,
    },
    {
      title: '金额',
      dataIndex: 'amount',
      width: 100,
      render: (value: number) => yuan(value),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (value: string) => (
        <Tag color={statusColors[value]}>{orderStatusLabels[value] ?? value}</Tag>
      ),
    },
    {
      title: '渠道交易号',
      dataIndex: 'channel_trade_no',
      width: 300,
      render: (value: string) =>
        value ? (
          <Typography.Text
            copyable={{ text: value }}
            ellipsis={{ tooltip: value }}
            style={{ fontSize: 12 }}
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
      width: 160,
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
      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={6}>
          <Card>
            <Statistic title="累计支付订单" value={stats?.paid_orders ?? 0} />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card>
            <Statistic
              title="累计收入"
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

      <Card>
        <Space wrap style={{ marginBottom: 16 }}>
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
            style={{ width: 160 }}
            value={channel}
            onChange={(value) => {
              setChannel(value);
              setPage(1);
            }}
            options={['wechat', 'alipay', 'apple'].map((value) => ({
              value,
              label: channelLabels[value],
            }))}
          />
        </Space>

        <Table
          rowKey="id"
          loading={ordersQuery.isLoading}
          columns={columns}
          dataSource={ordersQuery.data?.list ?? []}
          scroll={{ x: 1300 }}
          pagination={{
            current: page,
            pageSize: 20,
            total: ordersQuery.data?.total ?? 0,
            onChange: setPage,
            showSizeChanger: false,
          }}
        />
      </Card>
    </PageContainer>
  );
}
