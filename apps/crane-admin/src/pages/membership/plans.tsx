import { PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Checkbox,
  Empty,
  Form,
  Input,
  InputNumber,
  Modal,
  Select,
  Space,
  Table,
  type TableColumnsType,
  Tag,
  Typography,
} from 'antd';
import { useState } from 'react';
import {
  channelLabels,
  createPlan,
  deletePlan,
  type Entitlement,
  type Plan,
  type PlanPayload,
  planTypeLabels,
  listEntitlements,
  listPlans,
  updatePlan,
  yuan,
} from './service';

type FormValues = {
  plan_key: string;
  name: string;
  description?: string;
  type: PlanPayload['type'];
  sale_price: number;
  original_price: number;
  points_price: number;
  duration_days: number;
  stack_strategy: 'append' | 'replace';
  available_channels: string[];
  entitlement_keys: string[];
  apple_sku?: string;
  wechat_sku?: string;
  alipay_sku?: string;
  sort: number;
  is_active: boolean;
};

const saleChannels = ['wechat', 'alipay', 'apple'] as const;

function toFormValues(plan: Plan): FormValues {
  return {
    plan_key: plan.plan_key,
    name: plan.name,
    description: plan.description,
    type: plan.type,
    sale_price: plan.sale_price / 100,
    original_price: plan.original_price / 100,
    points_price: plan.points_price ?? 0,
    duration_days: plan.duration_days,
    stack_strategy: plan.stack_strategy,
    available_channels: plan.available_channels,
    entitlement_keys: plan.entitlement_keys,
    apple_sku: plan.channel_skus?.apple,
    wechat_sku: plan.channel_skus?.wechat,
    alipay_sku: plan.channel_skus?.alipay,
    sort: plan.sort,
    is_active: plan.is_active,
  };
}

function toPayload(values: FormValues): PlanPayload {
  return {
    plan_key: values.plan_key.trim(),
    name: values.name.trim(),
    description: values.description ?? '',
    type: values.type,
    sale_price: Math.round((values.sale_price ?? 0) * 100),
    original_price: Math.round((values.original_price ?? 0) * 100),
    points_price: Math.round(values.points_price ?? 0),
    duration_days: values.duration_days ?? 0,
    stack_strategy: values.stack_strategy,
    available_channels: values.available_channels ?? [],
    entitlement_keys: values.entitlement_keys ?? [],
    channel_skus: {
      apple: values.apple_sku?.trim() ?? '',
      wechat: values.wechat_sku?.trim() ?? '',
      alipay: values.alipay_sku?.trim() ?? '',
    },
    sort: values.sort ?? 0,
    is_active: values.is_active,
  };
}

export default function MembershipPlansPage() {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState<Plan | null>(null);
  const [open, setOpen] = useState(false);
  const [form] = Form.useForm<FormValues>();

  const channels = Form.useWatch('available_channels', form) ?? [];
  const needsBenefits = Form.useWatch('type', form) !== 'consumable';
  const plansQuery = useQuery({ queryKey: ['membership', 'plans'], queryFn: listPlans });
  const entitlementsQuery = useQuery({
    queryKey: ['membership', 'entitlements'],
    queryFn: listEntitlements,
  });

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['membership'] });

  const saveMutation = useMutation({
    mutationFn: (values: FormValues) =>
      editing
        ? updatePlan(editing.id, toPayload(values))
        : createPlan(toPayload(values)),
    onSuccess: () => {
      message.success('已保存');
      setOpen(false);
      void invalidate();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const removeMutation = useMutation({
    mutationFn: (id: number) => deletePlan(id),
    onSuccess: () => {
      message.success('已下架');
      void invalidate();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const openCreate = () => {
    setEditing(null);
    form.resetFields();
    form.setFieldsValue({
      type: 'subscription',
      duration_days: 30,
      stack_strategy: 'append',
      available_channels: ['apple'],
      entitlement_keys: [],
      sort: 0,
      is_active: true,
      sale_price: 0,
      original_price: 0,
      points_price: 0,
    });
    setOpen(true);
  };

  const openEdit = (plan: Plan) => {
    setEditing(plan);
    form.setFieldsValue(toFormValues(plan));
    setOpen(true);
  };

  const entitlements: Entitlement[] = entitlementsQuery.data?.list ?? [];

  const columns: TableColumnsType<Plan> = [
    {
      title: '套餐',
      dataIndex: 'name',
      width: 200,
      render: (_, plan) => (
        <Space orientation="vertical" size={2}>
          <Typography.Text strong style={{ whiteSpace: 'nowrap' }}>
            {plan.name}
          </Typography.Text>
          <Space size={4}>
            {plan.is_active ? (
              <Tag color="green" style={{ marginInlineEnd: 0 }}>
                在售
              </Tag>
            ) : (
              <Tag style={{ marginInlineEnd: 0 }}>已下架</Tag>
            )}
            <Typography.Text type="secondary" style={{ fontSize: 12 }}>
              {plan.plan_key}
            </Typography.Text>
          </Space>
        </Space>
      ),
    },
    {
      title: '价格',
      dataIndex: 'sale_price',
      width: 95,
      render: (_, plan) => (
        <Space orientation="vertical" size={0}>
          <Typography.Text strong>{yuan(plan.sale_price)}</Typography.Text>
          {plan.original_price > plan.sale_price ? (
            <Typography.Text delete type="secondary" style={{ fontSize: 12 }}>
              {yuan(plan.original_price)}
            </Typography.Text>
          ) : null}
          {plan.points_price > 0 ? (
            <Tag color="gold" style={{ marginInlineEnd: 0, fontSize: 11 }}>
              {plan.points_price} 积分
            </Tag>
          ) : null}
        </Space>
      ),
    },
    {
      title: '类型',
      dataIndex: 'type',
      width: 92,
      render: (value: Plan['type']) => planTypeLabels[value] ?? value,
    },
    {
      title: '时长',
      dataIndex: 'duration_days',
      width: 72,
      render: (days: number) => (days >= 9999 ? '永久' : `${days} 天`),
    },
    {
      title: '渠道 / 商品 ID',
      dataIndex: 'available_channels',
      width: 210,
      render: (channels: string[], plan) => {
        const list = channels ?? [];
        if (list.length === 0) {
          return <Typography.Text type="secondary">未配置</Typography.Text>;
        }
        const skuText = list
          .map((channel) => `${channelLabels[channel] ?? channel} ${plan.channel_skus?.[channel] || '未填'}`)
          .join('  ·  ');
        return (
          <Space orientation="vertical" size={2}>
            <Space wrap size={[0, 4]}>
              {list.map((channel) => (
                <Tag
                  key={channel}
                  color={plan.channel_skus?.[channel] ? undefined : 'warning'}
                >
                  {channelLabels[channel] ?? channel}
                </Tag>
              ))}
            </Space>
            <Typography.Text
              type="secondary"
              style={{ fontSize: 12, fontFamily: 'ui-monospace, Menlo, monospace' }}
              ellipsis={{ tooltip: skuText }}
            >
              {skuText}
            </Typography.Text>
          </Space>
        );
      },
    },
    {
      title: '权益',
      dataIndex: 'entitlement_keys',
      width: 98,
      render: (keys: string[]) => (
        <Space wrap size={[0, 4]}>
          {(keys ?? []).map((key) => (
            <Tag key={key} color="blue">
              {key}
            </Tag>
          ))}
        </Space>
      ),
    },
    {
      title: '操作',
      width: 130,
      render: (_, plan) => (
        <Space size={4}>
          <Button type="link" size="small" onClick={() => openEdit(plan)}>
            编辑
          </Button>
          {plan.is_active ? (
            <Button
              type="link"
              size="small"
              danger
              onClick={() =>
                modal.confirm({
                  title: `下架「${plan.name}」？`,
                  content: '下架后客户端付费墙不再展示，已购用户的权益不受影响。',
                  onOk: () => removeMutation.mutateAsync(plan.id),
                })
              }
            >
              下架
            </Button>
          ) : null}
        </Space>
      ),
    },
  ];

  return (
    <PageContainer
      title="会员套餐"
      subTitle="付费墙展示的价格、渠道商品 ID 与权益绑定都在这里配置，改价不需要发版"
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          onClick={() => {
            void plansQuery.refetch();
            void entitlementsQuery.refetch();
          }}
        >
          刷新
        </Button>,
        <Button key="create" type="primary" icon={<PlusOutlined />} onClick={openCreate}>
          新建套餐
        </Button>,
      ]}
    >
      <QueryState label="权益定义" query={entitlementsQuery} />
      <Card>
        <QueryState label="会员套餐" query={plansQuery}>
          <Table
            rowKey="id"
            loading={plansQuery.isLoading}
            columns={columns}
            dataSource={plansQuery.data?.list ?? []}
            pagination={false}
            tableLayout="fixed"
            scroll={{ x: 1100 }}
            locale={{ emptyText: <Empty description="还没有套餐，点右上角新建" image={Empty.PRESENTED_IMAGE_SIMPLE} /> }}
          />
        </QueryState>
      </Card>

      <Modal
        open={open}
        title={editing ? '编辑套餐' : '新建套餐'}
        width={640}
        styles={{ body: { maxHeight: '66vh', overflowY: 'auto', paddingRight: 8 } }}
        onCancel={() => !saveMutation.isPending && setOpen(false)}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
        okButtonProps={{ disabled: !entitlementsQuery.isSuccess }}
        forceRender
      >
        <Form
          form={form}
          layout="vertical"
          onFinish={(values) => saveMutation.mutate(values)}
        >
          <Space size="middle" style={{ display: 'flex' }}>
            <Form.Item
              name="plan_key"
              label="套餐标识"
              rules={[
                { required: true, message: '请输入套餐标识' },
                { pattern: /^[a-z0-9][a-z0-9_-]{1,63}$/, message: '套餐标识须为 2 至 64 位小写字母、数字、下划线或短横线，以字母或数字开头' },
              ]}
              style={{ flex: 1 }}
            >
              <Input maxLength={64} placeholder="vip_month" disabled={Boolean(editing)} />
            </Form.Item>
            <Form.Item
              name="name"
              label="名称"
              rules={[{ required: true, whitespace: true, message: '请输入名称' }]}
              style={{ flex: 1 }}
            >
              <Input maxLength={128} placeholder="月卡" />
            </Form.Item>
          </Space>

          <Form.Item name="description" label="描述">
            <Input.TextArea rows={2} maxLength={500} showCount />
          </Form.Item>

          <Space size="middle" style={{ display: 'flex' }}>
            <Form.Item
              name="type"
              label="类型"
              rules={[{ required: true }]}
              style={{ flex: 1 }}
            >
              <Select
                options={[
                  { value: 'subscription', label: '自动续费订阅' },
                  { value: 'one_time', label: '一次性购买' },
                  { value: 'consumable', label: '消耗型（不走权益）' },
                ]}
              />
            </Form.Item>
            <Form.Item
              name="duration_days"
              label="有效天数"
              extra="9999 天及以上为永久"
              rules={[{ required: needsBenefits, message: '请输入有效天数' }]}
              style={{ flex: 1 }}
            >
              <InputNumber min={1} max={36500} precision={0} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="stack_strategy" label="叠加策略" style={{ flex: 1 }}>
              <Select
                options={[
                  { value: 'append', label: '累加剩余时长' },
                  { value: 'replace', label: '覆盖为新的时长' },
                ]}
              />
            </Form.Item>
          </Space>

          <Space size="middle" style={{ display: 'flex' }}>
            <Form.Item name="sale_price" label="售价（元）" style={{ flex: 1 }}>
              <InputNumber min={0} precision={2} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="original_price" label="原价（元）" style={{ flex: 1 }}>
              <InputNumber min={0} precision={2} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item
              name="points_price"
              label="兑换所需积分"
              extra="填 0 表示不支持积分购买"
              style={{ flex: 1 }}
            >
              <InputNumber min={0} precision={0} style={{ width: '100%' }} />
            </Form.Item>
            <Form.Item name="sort" label="排序" style={{ flex: 1 }}>
              <InputNumber min={0} style={{ width: '100%' }} />
            </Form.Item>
          </Space>

          <Form.Item name="available_channels" label="售卖渠道">
            <Checkbox.Group
              options={saleChannels.map((channel) => ({
                label: channelLabels[channel],
                value: channel,
              }))}
            />
          </Form.Item>

          <Form.Item
            name="entitlement_keys"
            label="绑定权益"
            rules={[{ required: needsBenefits, type: 'array', min: needsBenefits ? 1 : 0, message: '至少绑定一个权益' }]}
          >
            <Select
              mode="multiple"
              placeholder="选择权益"
              options={entitlements.filter((item) => item.is_active).map((item) => ({
                value: item.key,
                label: `${item.name}（${item.key}）`,
              }))}
            />
          </Form.Item>

          <Typography.Paragraph type="secondary" style={{ marginBottom: 8 }}>
            只在勾选的渠道售卖。每个已选渠道都需填写与商户后台一致的商品 ID。
          </Typography.Paragraph>
          <Space size="middle" style={{ display: 'flex' }}>
            <Form.Item
              name="apple_sku"
              label="Apple 商品 ID"
              rules={[{ required: channels.includes('apple'), whitespace: true, message: '请填写 Apple 商品 ID' }]}
              style={{ flex: 1 }}
            >
              <Input placeholder="cn.crane.premium.month" />
            </Form.Item>
            <Form.Item
              name="wechat_sku"
              label="微信商品号"
              rules={[{ required: channels.includes('wechat'), whitespace: true, message: '请填写微信商品号' }]}
              style={{ flex: 1 }}
            >
              <Input placeholder="SKU_WX_MONTH" />
            </Form.Item>
            <Form.Item
              name="alipay_sku"
              label="支付宝商品号"
              rules={[{ required: channels.includes('alipay'), whitespace: true, message: '请填写支付宝商品号' }]}
              style={{ flex: 1 }}
            >
              <Input placeholder="SKU_ALI_MONTH" />
            </Form.Item>
          </Space>

          <Form.Item name="is_active" label="状态" valuePropName="checked">
            <Checkbox>立即上架</Checkbox>
          </Form.Item>
        </Form>
      </Modal>
    </PageContainer>
  );
}
