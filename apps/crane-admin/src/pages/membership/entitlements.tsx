import { PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Form,
  Input,
  Modal,
  Space,
  Switch,
  Table,
  type TableColumnsType,
  Tag,
  Typography,
} from 'antd';
import { useState } from 'react';
import {
  createEntitlement,
  deleteEntitlement,
  type Entitlement,
  listEntitlements,
  listPlans,
  updateEntitlement,
} from './service';

type FormValues = {
  key: string;
  name: string;
  description?: string;
  is_active: boolean;
};

export default function MembershipEntitlementsPage() {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const [editing, setEditing] = useState<Entitlement | null>(null);
  const [open, setOpen] = useState(false);
  const [form] = Form.useForm<FormValues>();

  const entitlementsQuery = useQuery({
    queryKey: ['membership', 'entitlements'],
    queryFn: listEntitlements,
  });
  const plansQuery = useQuery({ queryKey: ['membership', 'plans'], queryFn: listPlans });

  const invalidate = () => {
    void queryClient.invalidateQueries({ queryKey: ['membership', 'entitlements'] });
    void queryClient.invalidateQueries({ queryKey: ['membership', 'plans'] });
  };

  const saveMutation = useMutation({
    mutationFn: (values: FormValues) =>
      editing
        ? updateEntitlement(editing.id, {
            name: values.name,
            description: values.description ?? '',
            is_active: values.is_active,
          })
        : createEntitlement({
            key: values.key.trim(),
            name: values.name,
            description: values.description ?? '',
            is_active: values.is_active,
          }),
    onSuccess: () => {
      message.success(editing ? '已保存' : '已创建');
      setOpen(false);
      setEditing(null);
      invalidate();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const toggleMutation = useMutation({
    mutationFn: (item: Entitlement) =>
      item.is_active
        ? deleteEntitlement(item.id)
        : updateEntitlement(item.id, {
            name: item.name,
            description: item.description ?? '',
            is_active: true,
          }),
    onSuccess: (_, item) => {
      message.success(item.is_active ? '已停用' : '已启用');
      invalidate();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const plans = plansQuery.data?.list ?? [];
  const usedBy = (key: string) => plans.filter((plan) => plan.entitlement_keys?.includes(key));

  const columns: TableColumnsType<Entitlement> = [
    {
      title: '权益 Key',
      dataIndex: 'key',
      width: 200,
      render: (value: string, item) => (
        <Space orientation="vertical" size={0}>
          <Typography.Text
            copyable={{ text: value }}
            style={{ fontFamily: 'ui-monospace, SFMono-Regular, Menlo, monospace' }}
          >
            {value}
          </Typography.Text>
          <Typography.Text type="secondary" style={{ fontSize: 12 }}>
            {item.name}
          </Typography.Text>
        </Space>
      ),
    },
    {
      title: '说明',
      dataIndex: 'description',
      render: (value: string) => value || <Typography.Text type="secondary">-</Typography.Text>,
    },
    {
      title: '绑定套餐',
      dataIndex: 'key',
      width: 240,
      render: (key: string) => {
        if (!plansQuery.isSuccess) return '—';
        const list = usedBy(key);
        if (list.length === 0) {
          return <Typography.Text type="secondary">未绑定</Typography.Text>;
        }
        return (
          <Space size={[4, 4]} wrap>
            {list.map((plan) => (
              <Tag key={plan.id}>{plan.name}</Tag>
            ))}
          </Space>
        );
      },
    },
    {
      title: '状态',
      dataIndex: 'is_active',
      width: 90,
      render: (value: boolean) =>
        value ? <Tag color="green">启用</Tag> : <Tag>停用</Tag>,
    },
    {
      title: '操作',
      width: 140,
      render: (_, item) => (
        <Space size={4}>
          <Button
            type="link"
            size="small"
            onClick={() => {
              setEditing(item);
              form.setFieldsValue({
                key: item.key,
                name: item.name,
                description: item.description,
                is_active: item.is_active,
              });
              setOpen(true);
            }}
          >
            编辑
          </Button>
          {item.is_active ? (
            <Button
              type="link"
              size="small"
              danger
              disabled={!plansQuery.isSuccess}
              onClick={() =>
                modal.confirm({
                  title: `停用权益「${item.key}」？`,
                  content:
                    usedBy(item.key).length > 0
                      ? '该权益仍被套餐绑定，停用后这些套餐将缺少对应权益，请先调整套餐。'
                      : '停用后客户端不再下发该 key，已购用户的历史凭证保留，可随时重新启用。',
                  okButtonProps: { danger: true },
                  okText: '停用',
                  onOk: () => toggleMutation.mutateAsync(item),
                })
              }
            >
              停用
            </Button>
          ) : (
            <Button
              type="link"
              size="small"
              onClick={() => toggleMutation.mutateAsync(item)}
            >
              启用
            </Button>
          )}
        </Space>
      ),
    },
  ];

  return (
    <PageContainer
      title="权益定义"
      subTitle="客户端只认 entitlement_key，套餐与卡密都绑定到这里的 key"
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          onClick={() => {
            void entitlementsQuery.refetch();
            void plansQuery.refetch();
          }}
        >
          刷新
        </Button>,
        <Button
          key="create"
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => {
            setEditing(null);
            form.resetFields();
            form.setFieldsValue({ is_active: true });
            setOpen(true);
          }}
        >
          新建权益
        </Button>,
      ]}
    >
      <QueryState label="套餐引用" query={plansQuery} />
      <Card>
        <QueryState label="权益定义" query={entitlementsQuery}>
          <Table
            rowKey="id"
            loading={entitlementsQuery.isLoading}
            columns={columns}
            dataSource={entitlementsQuery.data?.list ?? []}
            pagination={false}
          />
        </QueryState>
      </Card>

      <Modal
        open={open}
        title={editing ? `编辑权益 · ${editing.key}` : '新建权益'}
        onCancel={() => {
          setOpen(false);
          setEditing(null);
        }}
        onOk={() => form.submit()}
        confirmLoading={saveMutation.isPending}
        forceRender
      >
        <Form
          form={form}
          layout="vertical"
          initialValues={{ is_active: true }}
          onFinish={(values) => saveMutation.mutate(values)}
        >
          <Form.Item
            name="key"
            label="权益 Key"
            tooltip="客户端用它判断功能开关，创建后不可修改，建议用英文小写下划线，例如 premium"
            rules={[
              { required: true, message: '请输入权益 Key' },
              { pattern: /^[a-z0-9][a-z0-9_-]{1,63}$/, message: '请输入 2 至 64 位小写字母、数字、下划线或短横线，以字母或数字开头' },
            ]}
          >
            <Input placeholder="premium" disabled={Boolean(editing)} maxLength={64} />
          </Form.Item>
          <Form.Item
            name="name"
            label="展示名称"
            rules={[{ required: true, whitespace: true, message: '请输入名称' }]}
          >
            <Input placeholder="高级会员" maxLength={128} />
          </Form.Item>
          <Form.Item name="description" label="说明">
            <Input.TextArea rows={2} maxLength={1000} placeholder="这个权益解锁什么能力" />
          </Form.Item>
          <Form.Item
            name="is_active"
            label="立即启用"
            valuePropName="checked"
            extra="停用的权益不会下发到客户端，但历史凭证保留"
          >
            <Switch />
          </Form.Item>
        </Form>
      </Modal>
    </PageContainer>
  );
}
