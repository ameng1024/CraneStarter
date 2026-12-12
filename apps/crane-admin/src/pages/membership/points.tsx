import { ReloadOutlined, SettingOutlined, UserAddOutlined } from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Empty,
  Form,
  Input,
  InputNumber,
  Modal,
  Row,
  Select,
  Space,
  Switch,
  Table,
  Tabs,
  type TableColumnsType,
  Tag,
  Typography,
} from 'antd';
import dayjs from 'dayjs';
import { useEffect, useState } from 'react';
import {
  adjustPoints,
  getPointsRule,
  listPointsAccounts,
  listPointsTransactions,
  type PointsAccount,
  type PointsRule,
  type PointsTransaction,
  pointsTypeLabels,
  updatePointsRule,
} from './service';

const monoFont = 'ui-monospace, SFMono-Regular, Menlo, monospace';

const typeColors: Record<string, string> = {
  earn: 'green',
  spend: 'blue',
  refund: 'purple',
  adjust: 'gold',
};

function shortUUID(value: string) {
  return value.length > 14 ? `${value.slice(0, 8)}…${value.slice(-4)}` : value;
}

function AccountTab() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [page, setPage] = useState(1);
  const [keyword, setKeyword] = useState('');
  const [adjustOpen, setAdjustOpen] = useState(false);
  const [form] = Form.useForm<{ user_id: string; change: number; reason: string }>();

  const accountsQuery = useQuery({
    queryKey: ['points', 'accounts', page, keyword],
    queryFn: () =>
      listPointsAccounts({
        page,
        page_size: 20,
        keyword: keyword.trim() || undefined,
      }),
  });

  const adjustMutation = useMutation({
    mutationFn: (values: { user_id: string; change: number; reason: string }) =>
      adjustPoints({
        user_id: values.user_id.trim(),
        change: Math.round(values.change),
        reason: values.reason.trim(),
      }),
    onSuccess: (account) => {
      message.success(`调整成功，当前余额 ${account.balance} 分`);
      setAdjustOpen(false);
      void queryClient.invalidateQueries({ queryKey: ['points'] });
    },
    onError: (error: Error) => message.error(error.message),
  });

  const columns: TableColumnsType<PointsAccount> = [
    {
      title: '用户',
      dataIndex: 'user_id',
      render: (value: string) => (
        <Typography.Text
          copyable={{ text: value }}
          title={value}
          style={{ fontFamily: monoFont, fontSize: 12 }}
        >
          {shortUUID(value)}
        </Typography.Text>
      ),
    },
    {
      title: '当前余额',
      dataIndex: 'balance',
      width: 110,
      align: 'right',
      render: (value: number) => <Typography.Text strong>{value}</Typography.Text>,
    },
    {
      title: '累计获得',
      dataIndex: 'total_earned',
      width: 100,
      align: 'right',
    },
    {
      title: '累计消耗',
      dataIndex: 'total_spent',
      width: 100,
      align: 'right',
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      width: 140,
      render: (value: string) => dayjs(value).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: '操作',
      width: 96,
      render: (_, account) => (
        <Button
          type="link"
          size="small"
          onClick={() => {
            form.setFieldsValue({
              user_id: account.user_id,
              change: 0,
              reason: '',
            });
            setAdjustOpen(true);
          }}
        >
          调整
        </Button>
      ),
    },
  ];

  return (
    <>
      <Space wrap style={{ marginBottom: 16 }}>
        <Input.Search
          allowClear
          placeholder="用户 ID"
          style={{ width: 280 }}
          onSearch={(value) => {
            setKeyword(value);
            setPage(1);
          }}
        />
        <Button
          icon={<UserAddOutlined />}
          onClick={() => {
            form.resetFields();
            setAdjustOpen(true);
          }}
        >
          发放 / 扣减积分
        </Button>
      </Space>
      <QueryState label="积分账户" query={accountsQuery}>
        <Table
          rowKey="id"
          loading={accountsQuery.isLoading}
          columns={columns}
          dataSource={accountsQuery.data?.list ?? []}
          pagination={{
            current: page,
            pageSize: 20,
            total: accountsQuery.data?.total ?? 0,
            showSizeChanger: false,
            onChange: setPage,
          }}
          locale={{
            emptyText: (
              <Empty description="还没有用户拥有积分" image={Empty.PRESENTED_IMAGE_SIMPLE} />
            ),
          }}
        />
      </QueryState>

      <Modal
        open={adjustOpen}
        title="调整积分"
        onCancel={() => !adjustMutation.isPending && setAdjustOpen(false)}
        onOk={() => form.submit()}
        confirmLoading={adjustMutation.isPending}
        okText="提交"
        forceRender
      >
        <Form form={form} layout="vertical" onFinish={(values) => adjustMutation.mutate(values)}>
          <Form.Item
            name="user_id"
            label="用户 ID"
            rules={[{ required: true, whitespace: true, message: '请填写用户 ID' }]}
          >
            <Input placeholder="用户 UUID" style={{ fontFamily: monoFont }} />
          </Form.Item>
          <Form.Item
            name="change"
            label="积分变动"
            extra="正数发放，负数扣减；扣减不能超过当前余额"
            rules={[
              { required: true, message: '请填写变动数量' },
              { validator: (_, n) => n === 0 ? Promise.reject(new Error('变动数量不能为 0')) : Promise.resolve() },
            ]}
          >
            <InputNumber style={{ width: '100%' }} precision={0} placeholder="例如 500 或 -200" />
          </Form.Item>
          <Form.Item
            name="reason"
            label="原因"
            rules={[{ required: true, whitespace: true, message: '请填写调整原因' }]}
          >
            <Input placeholder="活动补偿 / 客诉补偿 / 数据修正" maxLength={255} />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
}

function TransactionTab() {
  const [page, setPage] = useState(1);
  const [userId, setUserId] = useState('');
  const [type, setType] = useState<string | undefined>();

  const transactionsQuery = useQuery({
    queryKey: ['points', 'transactions', page, userId, type],
    queryFn: () =>
      listPointsTransactions({
        page,
        page_size: 20,
        user_id: userId.trim() || undefined,
        type,
      }),
  });

  const columns: TableColumnsType<PointsTransaction> = [
    {
      title: '类型',
      dataIndex: 'type',
      width: 110,
      render: (value: string) => (
        <Tag color={typeColors[value]}>{pointsTypeLabels[value] ?? value}</Tag>
      ),
    },
    {
      title: '变动',
      dataIndex: 'change',
      width: 100,
      align: 'right',
      render: (value: number) => (
        <Typography.Text strong type={value > 0 ? 'success' : 'danger'}>
          {value > 0 ? `+${value}` : value}
        </Typography.Text>
      ),
    },
    {
      title: '变动后余额',
      dataIndex: 'balance_after',
      width: 110,
      align: 'right',
    },
    {
      title: '用户',
      dataIndex: 'user_id',
      width: 140,
      render: (value: string) => (
        <Typography.Text title={value} style={{ fontFamily: monoFont, fontSize: 12 }}>
          {shortUUID(value)}
        </Typography.Text>
      ),
    },
    {
      title: '关联单据',
      dataIndex: 'ref_id',
      width: 200,
      render: (value: string, record) =>
        value ? (
          <Typography.Text style={{ fontFamily: monoFont, fontSize: 12 }} copyable={{ text: value }}>
            {record.ref_type}:{value}
          </Typography.Text>
        ) : (
          '-'
        ),
    },
    {
      title: '备注',
      dataIndex: 'remark',
      render: (value: string) => (
        <Typography.Text ellipsis={{ tooltip: value }} style={{ fontSize: 12 }}>
          {value || '-'}
        </Typography.Text>
      ),
    },
    {
      title: '时间',
      dataIndex: 'created_at',
      width: 140,
      render: (value: string) => dayjs(value).format('YYYY-MM-DD HH:mm'),
    },
  ];

  return (
    <>
      <Space wrap style={{ marginBottom: 16 }}>
        <Input.Search
          allowClear
          placeholder="用户 ID"
          style={{ width: 280 }}
          onSearch={(value) => {
            setUserId(value);
            setPage(1);
          }}
        />
        <Select
          allowClear
          placeholder="全部类型"
          style={{ width: 140 }}
          value={type}
          onChange={(value) => {
            setType(value);
            setPage(1);
          }}
          options={Object.entries(pointsTypeLabels).map(([value, label]) => ({
            value,
            label,
          }))}
        />
      </Space>
      <QueryState label="积分流水" query={transactionsQuery}>
        <Table
          rowKey="id"
          loading={transactionsQuery.isLoading}
          columns={columns}
          dataSource={transactionsQuery.data?.list ?? []}
          scroll={{ x: 1000 }}
          pagination={{
            current: page,
            pageSize: 20,
            total: transactionsQuery.data?.total ?? 0,
            showSizeChanger: false,
            onChange: setPage,
          }}
          locale={{
            emptyText: <Empty description="没有积分流水" image={Empty.PRESENTED_IMAGE_SIMPLE} />,
          }}
        />
      </QueryState>
    </>
  );
}

function RuleTab() {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [form] = Form.useForm<PointsRule>();

  const ruleQuery = useQuery({ queryKey: ['points', 'rule'], queryFn: getPointsRule });

  const [editingBase, setEditingBase] = useState<PointsRule>();
  // React Query reuses the data object on an unchanged refresh.
  const changed = editingBase !== undefined && editingBase !== ruleQuery.data;
  useEffect(() => {
    if (!editingBase && ruleQuery.data) {
      form.setFieldsValue(ruleQuery.data);
    }
  }, [ruleQuery.data, form, editingBase]);

  const saveMutation = useMutation({
    mutationFn: (values: PointsRule) => updatePointsRule(values),
    onSuccess: (saved) => {
      queryClient.setQueryData(['points', 'rule'], saved);
      setEditingBase(undefined);
      message.success('积分规则已保存');
      void queryClient.invalidateQueries({ queryKey: ['points'] });
    },
    onError: (error: Error) => message.error(error.message),
  });

  return (
    <Row gutter={[16, 16]}>
      <Col xs={24} lg={14}>
        <QueryState label="积分规则" query={ruleQuery}>
          <Card title="积分规则" loading={ruleQuery.isLoading}>
            <Alert
              type="info"
              showIcon
              style={{ marginBottom: 16 }}
              title="积分按消费金额赠送，兑换按套餐定价"
              description="现金订单支付成功后按消费金额返积分。用户兑换套餐时一次性扣除套餐标示的全部积分，暂不支持抵扣部分现金。"
            />
            {changed && (
              <Alert
                type="warning"
                showIcon
                title="积分规则已更新，请核对后重新编辑"
                description={ruleQuery.data?.enabled
                  ? `最新规则为每消费 1 元返 ${ruleQuery.data.earn_per_yuan} 积分`
                  : '最新规则已停用积分'}
                action={
                  <Button onClick={() => setEditingBase(undefined)}>
                    放弃修改并加载最新规则
                  </Button>
                }
              />
            )}
            <Form
              form={form}
              layout="vertical"
              disabled={ruleQuery.isError || changed || saveMutation.isPending}
              onValuesChange={() => setEditingBase((base) => base ?? ruleQuery.data)}
              onFinish={(values) => {
                if (ruleQuery.isSuccess && !changed && !saveMutation.isPending) {
                  saveMutation.mutate(values);
                }
              }}
            >
              <Form.Item name="enabled" label="启用积分" valuePropName="checked">
                <Switch checkedChildren="开" unCheckedChildren="关" />
              </Form.Item>
              <Form.Item
                name="earn_per_yuan"
                label="每消费 1 元返积分"
                extra="0 表示现金支付不返积分"
                rules={[{ required: true, message: '请输入每元返还的积分数' }]}
              >
                <InputNumber min={0} max={10000} precision={0} style={{ width: '100%' }} />
              </Form.Item>
              <Form.Item name="redeem_per_yuan" hidden>
                <InputNumber />
              </Form.Item>
              <Form.Item name="min_redeem" hidden>
                <InputNumber />
              </Form.Item>
              <Button type="primary" htmlType="submit" loading={saveMutation.isPending}>
                保存规则
              </Button>
            </Form>
          </Card>
        </QueryState>
      </Col>
      <Col xs={24} lg={10}>
        <Card title="怎么用">
          <Typography.Paragraph type="secondary">
            1. 在「会员套餐」里给套餐填一个<b>积分价</b>，用户就能用积分直接兑换该套餐。
          </Typography.Paragraph>
          <Typography.Paragraph type="secondary">
            2. 用户现金支付成功后自动按规则返积分，积分流水中可见来源订单号。
          </Typography.Paragraph>
          <Typography.Paragraph type="secondary">
            3. 积分订单一律整单退款，退款成功时积分自动退回账户并抵扣掉已发权益。
          </Typography.Paragraph>
          <Typography.Paragraph type="secondary">
            4. 客诉补偿可以直接在「积分账户」里人工加减，理由会写进流水。
          </Typography.Paragraph>
        </Card>
      </Col>
    </Row>
  );
}

export default function MembershipPointsPage() {
  const queryClient = useQueryClient();
  const [tab, setTab] = useState('accounts');

  return (
    <PageContainer
      title="积分系统"
      subTitle="查看消费返积分、套餐兑换和退款退回记录"
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          onClick={() => void queryClient.invalidateQueries({ queryKey: ['points'] })}
        >
          刷新
        </Button>,
      ]}
    >
      <Card>
        <Tabs
          activeKey={tab}
          onChange={setTab}
          items={[
            { key: 'accounts', label: '积分账户', children: <AccountTab /> },
            { key: 'transactions', label: '积分流水', children: <TransactionTab /> },
            {
              key: 'rule',
              label: (
                <span>
                  <SettingOutlined /> 规则配置
                </span>
              ),
              children: <RuleTab />,
            },
          ]}
        />
      </Card>
    </PageContainer>
  );
}
