import { PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Descriptions,
  Drawer,
  Empty,
  Form,
  Input,
  InputNumber,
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
  cancelRefund,
  channelLabels,
  createRefund,
  finishRefund,
  getRefundSummary,
  listRefunds,
  type Refund,
  refundStatusLabels,
  yuan,
} from './service';

const monoFont = 'ui-monospace, SFMono-Regular, Menlo, monospace';

const statusColors: Record<string, string> = {
  pending: 'gold',
  success: 'green',
  failed: 'red',
  canceled: 'default',
};

function shortUUID(value: string) {
  return value.length > 14 ? `${value.slice(0, 8)}…${value.slice(-4)}` : value;
}

type CreateValues = {
  order_no: string;
  amount?: number;
  reason: string;
  remark?: string;
};

type FinishValues = {
  channel_refund_no?: string;
  remark?: string;
};

export default function MembershipRefundsPage() {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [status, setStatus] = useState<string | undefined>();
  const [channel, setChannel] = useState<string | undefined>();
  const [keyword, setKeyword] = useState('');
  const [createOpen, setCreateOpen] = useState(false);
  const [createForm] = Form.useForm<CreateValues>();
  const [detail, setDetail] = useState<Refund | null>(null);
  const [finishTarget, setFinishTarget] = useState<{
    refund: Refund;
    success: boolean;
  } | null>(null);
  const [finishForm] = Form.useForm<FinishValues>();

  const refundsQuery = useQuery({
    queryKey: ['refunds', page, status, channel, keyword],
    queryFn: () =>
      listRefunds({
        page,
        page_size: 20,
        status,
        channel,
        keyword: keyword.trim() || undefined,
      }),
  });

  const summaryQuery = useQuery({
    queryKey: ['refunds', 'summary'],
    queryFn: getRefundSummary,
  });
  const summary = summaryQuery.data;

  const refresh = () => {
    void refundsQuery.refetch();
    void summaryQuery.refetch();
  };

  const createMutation = useMutation({
    mutationFn: (values: CreateValues) =>
      createRefund({
        order_no: values.order_no.trim(),
        amount:
          values.amount === undefined || values.amount === null
            ? undefined
            : Math.round(values.amount * 100),
        reason: values.reason.trim(),
        remark: values.remark?.trim(),
      }),
    onSuccess: (record) => {
      message.success(
        record.status === 'success'
          ? `已退款 ${record.refund_no}`
          : `已生成退款工单 ${record.refund_no}，请去商户后台操作后回填`,
      );
      setCreateOpen(false);
      refresh();
      void queryClient.invalidateQueries({ queryKey: ['membership'] });
    },
    onError: (error: Error) => message.error(error.message),
  });

  const finishMutation = useMutation({
    mutationFn: (input: {
      refund: Refund;
      success: boolean;
      values: FinishValues;
    }) =>
      finishRefund(input.refund.refund_no, {
        success: input.success,
        channel_refund_no: input.values.channel_refund_no?.trim(),
        remark: input.values.remark?.trim(),
      }),
    onSuccess: (record) => {
      message.success(
        record.status === 'success' ? '已确认退款成功' : '已标记为退款失败',
      );
      setFinishTarget(null);
      setDetail(null);
      refresh();
      void queryClient.invalidateQueries({ queryKey: ['membership'] });
    },
    onError: (error: Error) => message.error(error.message),
  });

  const cancelMutation = useMutation({
    mutationFn: (refundNo: string) => cancelRefund(refundNo),
    onSuccess: () => {
      message.success('已撤销退款单');
      setDetail(null);
      refresh();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const openFinish = (refund: Refund, success: boolean) => {
    setFinishTarget({ refund, success });
    finishForm.resetFields();
  };

  const columns: TableColumnsType<Refund> = [
    {
      title: '退款单号',
      dataIndex: 'refund_no',
      width: 200,
      render: (_, record) => (
        <Typography.Text
          copyable={{ text: record.refund_no }}
          style={{ fontFamily: monoFont, fontSize: 13, whiteSpace: 'nowrap' }}
        >
          {record.refund_no}
        </Typography.Text>
      ),
    },
    {
      title: '订单号 / 用户',
      dataIndex: 'order_no',
      width: 210,
      render: (_, record) => (
        <Space orientation="vertical" size={0}>
          <Typography.Text
            copyable={{ text: record.order_no }}
            style={{ fontFamily: monoFont, fontSize: 13, whiteSpace: 'nowrap' }}
          >
            {record.order_no}
          </Typography.Text>
          <Typography.Text
            type="secondary"
            title={record.user_id}
            style={{ fontSize: 12, fontFamily: monoFont }}
          >
            {shortUUID(record.user_id)}
          </Typography.Text>
        </Space>
      ),
    },
    {
      title: '渠道',
      dataIndex: 'channel',
      width: 104,
      render: (value: string) => channelLabels[value] ?? value,
    },
    {
      title: '退款内容',
      dataIndex: 'amount',
      width: 110,
      align: 'right',
      render: (_, record) =>
        record.points_refund > 0 ? (
          <Typography.Text strong>{record.points_refund} 积分</Typography.Text>
        ) : (
          <Typography.Text strong>{yuan(record.amount)}</Typography.Text>
        ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 100,
      render: (value: string) => (
        <Tag color={statusColors[value]}>{refundStatusLabels[value] ?? value}</Tag>
      ),
    },
    {
      title: '原因',
      dataIndex: 'reason',
      width: 170,
      render: (value: string) => (
        <Typography.Text ellipsis={{ tooltip: value }} style={{ fontSize: 13 }}>
          {value}
        </Typography.Text>
      ),
    },
    {
      title: '时间',
      dataIndex: 'created_at',
      width: 100,
      render: (value: string) => dayjs(value).format('MM-DD HH:mm'),
    },
    {
      title: '操作',
      width: 156,
      render: (_, record) => (
        <Space size={4}>
          <Button type="link" size="small" onClick={() => setDetail(record)}>
            详情
          </Button>
          {record.status === 'pending' ? (
            <>
              <Button type="link" size="small" onClick={() => openFinish(record, true)}>
                已退款
              </Button>
              <Button
                type="link"
                size="small"
                danger
                onClick={() => openFinish(record, false)}
              >
                失败
              </Button>
            </>
          ) : null}
        </Space>
      ),
    },
  ];

  return (
    <PageContainer
      title="退款管理"
      subTitle="微信 / 支付宝 / Apple 退款在商户后台操作后回来回填；积分与后台发放的单子直接本地完成"
      extra={[
        <Button key="refresh" icon={<ReloadOutlined />} onClick={refresh}>
          刷新
        </Button>,
        <Button
          key="create"
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => {
            createForm.resetFields();
            setCreateOpen(true);
          }}
        >
          发起退款
        </Button>,
      ]}
    >
      <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={8}>
          <Card>
            <Statistic title="待渠道退款" value={summary?.pending_count ?? 0} />
          </Card>
        </Col>
        <Col xs={12} md={8}>
          <Card>
            <Statistic
              title="累计退款金额"
              value={summary ? summary.refunded_amount / 100 : 0}
              precision={2}
              prefix="¥"
            />
          </Card>
        </Col>
        <Col xs={12} md={8}>
          <Card>
            <Statistic title="已退款单数" value={summary?.refunded_count ?? 0} />
          </Card>
        </Col>
      </Row>

      <Card>
        <Space wrap style={{ marginBottom: 16 }}>
          <Select
            allowClear
            placeholder="全部状态"
            style={{ width: 140 }}
            value={status}
            onChange={(value) => {
              setStatus(value);
              setPage(1);
            }}
            options={Object.entries(refundStatusLabels).map(([value, label]) => ({
              value,
              label,
            }))}
          />
          <Select
            allowClear
            placeholder="全部渠道"
            style={{ width: 140 }}
            value={channel}
            onChange={(value) => {
              setChannel(value);
              setPage(1);
            }}
            options={['wechat', 'alipay', 'apple', 'points', 'admin', 'card'].map(
              (value) => ({ value, label: channelLabels[value] ?? value }),
            )}
          />
          <Input.Search
            allowClear
            placeholder="退单号 / 订单号 / 渠道退款单号"
            style={{ width: 280 }}
            onSearch={(value) => {
              setKeyword(value);
              setPage(1);
            }}
          />
        </Space>

        <Table
          rowKey="id"
          loading={refundsQuery.isLoading}
          columns={columns}
          dataSource={refundsQuery.data?.list ?? []}
          scroll={{ x: 1120 }}
          pagination={{
            current: page,
            pageSize: 20,
            total: refundsQuery.data?.total ?? 0,
            showSizeChanger: false,
            onChange: setPage,
          }}
          locale={{
            emptyText: (
              <Empty
                description="还没有退款单"
                image={Empty.PRESENTED_IMAGE_SIMPLE}
              />
            ),
          }}
        />
      </Card>

      {/* 发起退款 */}
      <Drawer
        open={createOpen}
        title="发起退款"
        width={480}
        onClose={() => setCreateOpen(false)}
        extra={
          <Button
            type="primary"
            loading={createMutation.isPending}
            onClick={() => createForm.submit()}
          >
            提交
          </Button>
        }
      >
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          title="退款口径"
          description="微信 / 支付宝 / Apple 会生成“待渠道退款”工单，需去对应后台完成退款后回填退款单号；积分订单整单退积分。留空金额表示按剩余可退金额全额退。"
        />
        <Form
          form={createForm}
          layout="vertical"
          onFinish={(values) => createMutation.mutate(values)}
        >
          <Form.Item
            name="order_no"
            label="订单号"
            rules={[{ required: true, message: '请填写要退款的订单号' }]}
          >
            <Input placeholder="M2026..." style={{ fontFamily: monoFont }} />
          </Form.Item>
          <Form.Item
            name="amount"
            label="退款金额（元）"
            extra="部分退款填金额，全额退款留空；积分订单不要填金额"
          >
            <InputNumber min={0.01} precision={2} style={{ width: '100%' }} />
          </Form.Item>
          <Form.Item
            name="reason"
            label="退款原因"
            rules={[{ required: true, message: '请填写退款原因' }]}
          >
            <Input placeholder="用户申请退款 / 重复支付 / 功能异常补偿" maxLength={200} />
          </Form.Item>
          <Form.Item name="remark" label="内部备注">
            <Input.TextArea rows={3} maxLength={500} showCount />
          </Form.Item>
        </Form>
      </Drawer>

      {/* 回填渠道退款结果 */}
      <Drawer
        open={Boolean(finishTarget)}
        title={finishTarget?.success ? '确认退款成功' : '标记退款失败'}
        width={460}
        onClose={() => setFinishTarget(null)}
        extra={
          <Button
            type={finishTarget?.success ? 'primary' : 'primary'}
            danger={!finishTarget?.success}
            loading={finishMutation.isPending}
            onClick={() => finishForm.submit()}
          >
            确定
          </Button>
        }
      >
        <Descriptions column={1} size="small" style={{ marginBottom: 16 }}>
          <Descriptions.Item label="退款单号">
            <span style={{ fontFamily: monoFont }}>{finishTarget?.refund.refund_no}</span>
          </Descriptions.Item>
          <Descriptions.Item label="订单号">
            <span style={{ fontFamily: monoFont }}>{finishTarget?.refund.order_no}</span>
          </Descriptions.Item>
          <Descriptions.Item label="金额">
            {finishTarget?.refund.points_refund
              ? `${finishTarget.refund.points_refund} 积分`
              : yuan(finishTarget?.refund.amount ?? 0)}
          </Descriptions.Item>
        </Descriptions>
        <Form
          form={finishForm}
          layout="vertical"
          onFinish={(values) => {
            if (!finishTarget) return;
            finishMutation.mutate({
              refund: finishTarget.refund,
              success: finishTarget.success,
              values,
            });
          }}
        >
          {finishTarget?.success ? (
            <Form.Item
              name="channel_refund_no"
              label="渠道退款单号"
              extra="微信 / 支付宝后台的退款单号，便于财务对账查询"
            >
              <Input placeholder="50300..." style={{ fontFamily: monoFont }} />
            </Form.Item>
          ) : null}
          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={3} maxLength={500} showCount />
          </Form.Item>
        </Form>
      </Drawer>

      {/* 详情 */}
      <Drawer
        open={Boolean(detail)}
        title="退款单详情"
        width={520}
        onClose={() => setDetail(null)}
        extra={
          detail?.status === 'pending' ? (
            <Space>
              <Button onClick={() => openFinish(detail, true)}>已退款</Button>
              <Button
                onClick={() =>
                  modal.confirm({
                    title: '撤销这张退款单？',
                    content: '撤销不会有资金变动，订单仍保持原状态。',
                    onOk: () => cancelMutation.mutateAsync(detail.refund_no),
                  })
                }
              >
                撤销
              </Button>
            </Space>
          ) : null
        }
      >
        {detail ? (
          <Descriptions column={1} size="small" bordered>
            <Descriptions.Item label="退款单号">
              <span style={{ fontFamily: monoFont }}>{detail.refund_no}</span>
            </Descriptions.Item>
            <Descriptions.Item label="状态">
              <Tag color={statusColors[detail.status]}>
                {refundStatusLabels[detail.status] ?? detail.status}
              </Tag>
            </Descriptions.Item>
            <Descriptions.Item label="订单号">
              <Typography.Text
                copyable={{ text: detail.order_no }}
                style={{ fontFamily: monoFont }}
              >
                {detail.order_no}
              </Typography.Text>
            </Descriptions.Item>
            <Descriptions.Item label="用户">{detail.user_id}</Descriptions.Item>
            <Descriptions.Item label="渠道">
              {channelLabels[detail.channel] ?? detail.channel}
            </Descriptions.Item>
            <Descriptions.Item label="退款金额">
              {detail.points_refund > 0
                ? `${detail.points_refund} 积分`
                : yuan(detail.amount)}
            </Descriptions.Item>
            <Descriptions.Item label="渠道退款单号">
              {detail.channel_refund_no || '-'}
            </Descriptions.Item>
            <Descriptions.Item label="原因">{detail.reason}</Descriptions.Item>
            <Descriptions.Item label="备注">{detail.remark || '-'}</Descriptions.Item>
            <Descriptions.Item label="完成时间">
              {detail.finished_at
                ? dayjs(detail.finished_at).format('YYYY-MM-DD HH:mm:ss')
                : '-'}
            </Descriptions.Item>
            <Descriptions.Item label="创建时间">
              {dayjs(detail.created_at).format('YYYY-MM-DD HH:mm:ss')}
            </Descriptions.Item>
          </Descriptions>
        ) : null}
      </Drawer>
    </PageContainer>
  );
}
