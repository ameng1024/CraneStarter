import { InboxOutlined, ReloadOutlined } from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  DatePicker,
  Descriptions,
  Drawer,
  Empty,
  Form,
  Row,
  Select,
  Space,
  Statistic,
  Switch,
  Table,
  type TableColumnsType,
  Tag,
  Typography,
  Upload,
} from 'antd';
import dayjs, { type Dayjs } from 'dayjs';
import { useState } from 'react';
import {
  channelLabels,
  deleteBatch,
  diffTypeColors,
  diffTypeLabels,
  type DiffType,
  getBatch,
  importBill,
  type ReconcileBatch,
  type ReconcileItem,
  listBatches,
  yuan,
} from './service';

const monoFont = 'ui-monospace, SFMono-Regular, Menlo, monospace';

const billChannels = ['wechat', 'alipay', 'apple'] as const;

type ImportValues = {
  channel: string;
  bill_date: Dayjs;
};

export default function MembershipReconcilePage() {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [channel, setChannel] = useState<string | undefined>();
  const [importForm] = Form.useForm<ImportValues>();
  const [file, setFile] = useState<File | null>(null);
  const [detailId, setDetailId] = useState<number | null>(null);
  const [diffOnly, setDiffOnly] = useState(true);

  const batchesQuery = useQuery({
    queryKey: ['reconcile', 'batches', page, channel],
    queryFn: () => listBatches({ page, page_size: 20, channel }),
  });

  const detailQuery = useQuery({
    queryKey: ['reconcile', 'batch', detailId, diffOnly],
    queryFn: () => getBatch(detailId as number, diffOnly),
    enabled: detailId !== null,
  });

  const importMutation = useMutation({
    mutationFn: (values: ImportValues) => {
      if (!file) throw new Error('请选择账单 CSV 文件');
      return importBill({
        channel: values.channel,
        bill_date: values.bill_date.format('YYYY-MM-DD'),
        file,
      });
    },
    onSuccess: (batch) => {
      message.success(
        `导入完成：${batch.total_count} 笔，差异 ${batch.diff_count} 笔`,
      );
      setFile(null);
      setChannel(batch.channel);
      importForm.resetFields(['bill_date']);
      setPage(1);
      void queryClient.invalidateQueries({ queryKey: ['reconcile'] });
    },
    onError: (error: Error) => message.error(error.message),
  });

  const deleteMutation = useMutation({
    mutationFn: (id: number) => deleteBatch(id),
    onSuccess: () => {
      message.success('已删除该批次');
      if (detailId) setDetailId(null);
      void queryClient.invalidateQueries({ queryKey: ['reconcile'] });
    },
    onError: (error: Error) => message.error(error.message),
  });

  const batches = batchesQuery.data?.list ?? [];
  const totals = batches.reduce(
    (acc, item) => ({
      count: acc.count + item.total_count,
      amount: acc.amount + item.total_amount,
      diff: acc.diff + item.diff_count,
    }),
    { count: 0, amount: 0, diff: 0 },
  );

  const batchColumns: TableColumnsType<ReconcileBatch> = [
    {
      title: '批次号',
      dataIndex: 'batch_no',
      width: 190,
      render: (_, batch) => (
        <Space orientation="vertical" size={0}>
          <Typography.Text
            copyable={{ text: batch.batch_no }}
            style={{ fontFamily: monoFont, fontSize: 13 }}
          >
            {batch.batch_no}
          </Typography.Text>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {batch.file_name || '-'}
          </Typography.Text>
        </Space>
      ),
    },
    {
      title: '渠道',
      dataIndex: 'channel',
      width: 100,
      render: (value: string) => channelLabels[value] ?? value,
    },
    {
      title: '账单日期',
      dataIndex: 'bill_date',
      width: 110,
    },
    {
      title: '笔数',
      dataIndex: 'total_count',
      width: 80,
      align: 'right',
    },
    {
      title: '账单金额',
      dataIndex: 'total_amount',
      width: 110,
      align: 'right',
      render: (value: number) => yuan(value),
    },
    {
      title: '对平 / 差异',
      width: 130,
      align: 'right',
      render: (_, batch) => (
        <Space size={6}>
          <Tag color="green" style={{ marginInlineEnd: 0 }}>
            {batch.matched_count}
          </Tag>
          <Tag
            color={batch.diff_count > 0 ? 'red' : 'default'}
            style={{ marginInlineEnd: 0 }}
          >
            {batch.diff_count}
          </Tag>
        </Space>
      ),
    },
    {
      title: '导入时间',
      dataIndex: 'created_at',
      width: 130,
      render: (value: string) => dayjs(value).format('MM-DD HH:mm'),
    },
    {
      title: '操作',
      width: 130,
      fixed: 'right',
      render: (_, batch) => (
        <Space size={4}>
          <Button
            type="link"
            size="small"
            onClick={() => {
              setDetailId(batch.id);
              setDiffOnly(batch.diff_count > 0);
            }}
          >
            差异明细
          </Button>
          <Button
            type="link"
            size="small"
            danger
            onClick={() =>
              modal.confirm({
                title: '删除该对账批次？',
                content: '只删除本地对账记录，不影响订单与渠道账单。',
                onOk: () => deleteMutation.mutateAsync(batch.id),
              })
            }
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  const itemColumns: TableColumnsType<ReconcileItem> = [
    {
      title: '差异类型',
      dataIndex: 'diff_type',
      width: 110,
      render: (value: DiffType) => (
        <Tag color={diffTypeColors[value]}>{diffTypeLabels[value] ?? value}</Tag>
      ),
    },
    {
      title: '订单号',
      dataIndex: 'bill_order_no',
      width: 200,
      render: (_, item) => (
        <Typography.Text style={{ fontFamily: monoFont, fontSize: 12 }}>
          {item.bill_order_no || item.order_no || '-'}
        </Typography.Text>
      ),
    },
    {
      title: '账单金额',
      dataIndex: 'bill_amount',
      width: 95,
      align: 'right',
      render: (value: number) => (value ? yuan(value) : '-'),
    },
    {
      title: '本地金额',
      dataIndex: 'local_amount',
      width: 95,
      align: 'right',
      render: (value: number) => (value ? yuan(value) : '-'),
    },
    {
      title: '本地状态',
      dataIndex: 'local_status',
      width: 100,
      render: (value: string) => value || '-',
    },
    {
      title: '说明',
      dataIndex: 'note',
      render: (value: string) => (
        <Typography.Text type="secondary" style={{ fontSize: 12 }}>
          {value}
        </Typography.Text>
      ),
    },
  ];

  return (
    <PageContainer
      title="支付对账"
      subTitle="导入微信 / 支付宝 / Apple 账单，自动与本地订单逐笔比对，找出漏单、金额与状态差异"
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          onClick={() => void batchesQuery.refetch()}
        >
          刷新
        </Button>,
      ]}
    >
      <QueryState label="账单统计" query={batchesQuery}>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col xs={12} md={8}>
            <Card>
              <Statistic title="本页账单笔数" value={totals.count} />
            </Card>
          </Col>
          <Col xs={12} md={8}>
            <Card>
              <Statistic
                title="本页账单金额"
                value={totals.amount / 100}
                precision={2}
                prefix="¥"
              />
            </Card>
          </Col>
          <Col xs={12} md={8}>
            <Card>
              <Statistic
                title="本页差异笔数"
                value={totals.diff}
                styles={{ content: totals.diff ? { color: '#cf1322' } : undefined }}
              />
            </Card>
          </Col>
        </Row>
      </QueryState>

      <Card style={{ marginBottom: 16 }} title="导入账单">
        <Alert
          type="info"
          showIcon
          style={{ marginBottom: 16 }}
          title="账单文件"
          description="支持渠道后台导出的 CSV（微信带前置说明行、GB18030 或 UTF-8 均可）。文件上限 8 MiB。校验通过后新批次生效，上一批次自动归档。"
        />
        <Form
          form={importForm}
          layout="inline"
          initialValues={{ channel: 'wechat', bill_date: dayjs() }}
          disabled={importMutation.isPending}
          onFinish={(values) => importMutation.mutate(values)}
        >
          <Form.Item name="channel" label="渠道" rules={[{ required: true }]}>
            <Select
              style={{ width: 120 }}
              options={billChannels.map((value) => ({
                value,
                label: channelLabels[value] ?? value,
              }))}
            />
          </Form.Item>
          <Form.Item name="bill_date" label="账单日期" rules={[{ required: true }]}>
            <DatePicker allowClear={false} />
          </Form.Item>
          <Form.Item label="账单文件">
            <Upload
              accept=".csv,.txt"
              maxCount={1}
              beforeUpload={(picked) => {
                if (!/\.(csv|txt)$/i.test(picked.name) || !picked.size || picked.size > 8 * 1024 * 1024) {
                  setFile(null);
                  message.error('请选择非空的 CSV 或 TXT 文件，文件大小不能超过 8 MiB');
                  return Upload.LIST_IGNORE;
                }
                setFile(picked);
                return false;
              }}
              onChange={({ fileList }) => {
                if (!fileList.length) setFile(null);
              }}
              fileList={
                file
                  ? [{ uid: 'bill', name: file.name, status: 'done' as const }]
                  : []
              }
            >
              <Button icon={<InboxOutlined />}>选择 CSV</Button>
            </Upload>
          </Form.Item>
          <Form.Item>
            <Button
              type="primary"
              htmlType="submit"
              loading={importMutation.isPending}
              disabled={!file}
            >
              导入并比对
            </Button>
          </Form.Item>
        </Form>
      </Card>

      <Card>
        <Space wrap style={{ marginBottom: 16 }}>
          <Select
            allowClear
            placeholder="全部渠道"
            style={{ width: 140 }}
            value={channel}
            onChange={(value) => {
              setChannel(value);
              setPage(1);
            }}
            options={billChannels.map((value) => ({
              value,
              label: channelLabels[value] ?? value,
            }))}
          />
        </Space>
        <QueryState label="对账批次" query={batchesQuery}>
          <Table
            rowKey="id"
            loading={batchesQuery.isLoading}
            columns={batchColumns}
            dataSource={batches}
            scroll={{ x: 960 }}
            pagination={{
              current: page,
              pageSize: 20,
              total: batchesQuery.data?.total ?? 0,
              showSizeChanger: false,
              onChange: setPage,
            }}
            locale={{
              emptyText: (
                <Empty
                  description="还没有导入过账单"
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                />
              ),
            }}
          />
        </QueryState>
      </Card>

      <Drawer
        open={detailId !== null}
        title="对账差异明细"
        size={900}
        onClose={() => setDetailId(null)}
      >
        <QueryState label="对账明细" query={detailQuery}>
          {detailQuery.data ? (
            <>
              <Descriptions column={3} size="small" style={{ marginBottom: 12 }}>
                <Descriptions.Item label="批次">
                  {detailQuery.data.batch.batch_no}
                </Descriptions.Item>
                <Descriptions.Item label="渠道">
                  {channelLabels[detailQuery.data.batch.channel] ??
                    detailQuery.data.batch.channel}
                </Descriptions.Item>
                <Descriptions.Item label="账单日期">
                  {detailQuery.data.batch.bill_date}
                </Descriptions.Item>
                <Descriptions.Item label="笔数">
                  {detailQuery.data.batch.total_count}
                </Descriptions.Item>
                <Descriptions.Item label="账单原始金额">
                  {yuan(detailQuery.data.batch.total_amount)}
                </Descriptions.Item>
                <Descriptions.Item label="对平明细金额">
                  {detailQuery.data.batch.matched_amount == null
                    ? '—'
                    : yuan(detailQuery.data.batch.matched_amount)}
                </Descriptions.Item>
                <Descriptions.Item label="差异">
                  {detailQuery.data.batch.diff_count}
                </Descriptions.Item>
              </Descriptions>
              <Space style={{ marginBottom: 12 }}>
                <span>只看差异</span>
                <Switch checked={diffOnly} onChange={setDiffOnly} />
              </Space>
              <Table
                rowKey="id"
                size="small"
                loading={detailQuery.isFetching}
                columns={itemColumns}
                dataSource={detailQuery.data.items}
                pagination={{ pageSize: 20, showSizeChanger: false }}
                locale={{
                  emptyText: (
                    <Empty
                      description={diffOnly ? '没有差异，账全对上了' : '没有明细'}
                      image={Empty.PRESENTED_IMAGE_SIMPLE}
                    />
                  ),
                }}
              />
            </>
          ) : null}
        </QueryState>
      </Drawer>
    </PageContainer>
  );
}
