import { SearchOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Empty,
  Form,
  Input,
  InputNumber,
  Modal,
  Radio,
  Select,
  Space,
  Table,
  type TableColumnsType,
  Tag,
  Typography,
} from 'antd';
import { useSearchParams } from '@umijs/max';
import dayjs from 'dayjs';
import { useState } from 'react';
import { listUsers } from '@/services/crane/user';
import {
  channelLabels,
  grantEntitlement,
  listEntitlements,
  listPlans,
  listUserEntitlements,
  revokeEntitlement,
  setEntitlementActive,
  type UserEntitlement,
} from './service';

type GrantValues = {
  mode: 'plan' | 'entitlement';
  plan_key?: string;
  entitlement_key?: string;
  days?: number;
  remark?: string;
};

function statusTag(item: UserEntitlement) {
  if (!item.is_active) return <Tag>已冻结</Tag>;
  if (item.expire_at && dayjs(item.expire_at).isBefore(dayjs())) return <Tag>已过期</Tag>;
  return <Tag color="green">生效中</Tag>;
}

const monoFont = 'ui-monospace, SFMono-Regular, Menlo, monospace';

export default function MembershipUsersPage() {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const [searchParams, setSearchParams] = useSearchParams();
  const initialId = searchParams.get('user_id') ?? '';
  const [userId, setUserId] = useState(initialId);
  const [queryId, setQueryId] = useState(initialId);
  const [keyword, setKeyword] = useState('');
  const [open, setOpen] = useState(false);
  const [form] = Form.useForm<GrantValues>();
  const mode = Form.useWatch('mode', form);

  const entitlementsQuery = useQuery({
    queryKey: ['membership', 'entitlements'],
    queryFn: listEntitlements,
  });
  const plansQuery = useQuery({ queryKey: ['membership', 'plans'], queryFn: listPlans });
  const userSearchQuery = useQuery({
    queryKey: ['membership', 'user-search', keyword],
    queryFn: () => listUsers({ page: 1, pageSize: 10, keyword: keyword.trim() }),
    enabled: keyword.trim().length >= 2,
  });
  const userQuery = useQuery({
    queryKey: ['membership', 'user', queryId],
    queryFn: () => listUserEntitlements(queryId),
    enabled: Boolean(queryId),
  });

  const submitQuery = (id: string) => {
    const next = id.trim();
    setQueryId(next);
    const params = new URLSearchParams(searchParams);
    if (next) {
      params.set('user_id', next);
    } else {
      params.delete('user_id');
    }
    setSearchParams(params, { replace: true });
  };

  const refresh = () => {
    void userQuery.refetch();
    void queryClient.invalidateQueries({ queryKey: ['membership', 'stats'] });
  };

  const grantMutation = useMutation({
    mutationFn: (values: GrantValues) =>
      grantEntitlement(
        queryId,
        values.mode === 'plan'
          ? { plan_key: values.plan_key ?? '', remark: values.remark }
          : {
              entitlement_key: values.entitlement_key ?? '',
              days: values.days ?? 30,
              remark: values.remark,
            },
      ),
    onSuccess: () => {
      message.success('已发放');
      setOpen(false);
      refresh();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const revokeMutation = useMutation({
    mutationFn: (key: string) =>
      revokeEntitlement(queryId, { entitlement_key: key, remark: '后台收回' }),
    onSuccess: () => {
      message.success('已收回');
      refresh();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const activeMutation = useMutation({
    mutationFn: ({ key, active }: { key: string; active: boolean }) =>
      setEntitlementActive(queryId, key, active),
    onSuccess: () => {
      message.success('已更新');
      refresh();
    },
    onError: (error: Error) => message.error(error.message),
  });

  const columns: TableColumnsType<UserEntitlement> = [
    { title: '权益', dataIndex: 'entitlement_key', width: 160 },
    {
      title: '状态',
      dataIndex: 'is_active',
      width: 100,
      render: (_, item) => statusTag(item),
    },
    {
      title: '开始时间',
      dataIndex: 'start_at',
      width: 170,
      render: (value: string) => dayjs(value).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: '到期时间',
      dataIndex: 'expire_at',
      width: 170,
      render: (value: string | null) =>
        value ? dayjs(value).format('YYYY-MM-DD HH:mm') : '永久',
    },
    {
      title: '来源',
      dataIndex: 'source_channel',
      width: 120,
      render: (value: string) => channelLabels[value] ?? value,
    },
    {
      title: '操作',
      width: 200,
      render: (_, item) => (
        <Space>
          <Button
            size="small"
            onClick={() =>
              activeMutation.mutate({ key: item.entitlement_key, active: !item.is_active })
            }
          >
            {item.is_active ? '冻结' : '解冻'}
          </Button>
          <Button
            size="small"
            danger
            onClick={() =>
              modal.confirm({
                title: `收回「${item.entitlement_key}」？`,
                content: '收回后立即失效，并写入权益变更流水。',
                onOk: () => revokeMutation.mutateAsync(item.entitlement_key),
              })
            }
          >
            收回
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <PageContainer
      title="用户权益"
      subTitle="按用户名或用户 ID 查询，可手动发放、冻结与收回，全部操作留痕"
    >
      <Card>
        <Space wrap style={{ marginBottom: 16 }}>
          <Select
            showSearch
            allowClear
            placeholder="按用户名 / 邮箱查用户"
            style={{ width: 280 }}
            popupMatchSelectWidth={430}
            value={undefined}
            filterOption={false}
            onSearch={setKeyword}
            loading={userSearchQuery.isFetching}
            notFoundContent={
              keyword.trim().length < 2 ? '至少输入 2 个字符' : '没有匹配的用户'
            }
            options={(userSearchQuery.data?.list ?? []).map((user) => ({
              value: user.id,
              label: `${user.username}${user.email ? `（${user.email}）` : ''}`,
            }))}
            onChange={(value?: string) => {
              if (!value) return;
              setUserId(value);
              submitQuery(value);
              setKeyword('');
            }}
          />
          <Input
            allowClear
            placeholder="或直接粘贴用户 ID"
            title={userId}
            style={{ width: 400, fontSize: 12, fontFamily: monoFont }}
            value={userId}
            onChange={(event) => setUserId(event.target.value)}
            onPressEnter={() => submitQuery(userId)}
          />
          <Button type="primary" icon={<SearchOutlined />} onClick={() => submitQuery(userId)}>
            查询
          </Button>
          <Button
            disabled={!queryId}
            onClick={() => {
              form.resetFields();
              form.setFieldsValue({ mode: 'plan', days: 30 });
              setOpen(true);
            }}
          >
            发放权益
          </Button>
        </Space>

        {queryId ? (
          <>
            <Space size={4} style={{ marginBottom: 12 }}>
              <Typography.Text type="secondary">当前用户</Typography.Text>
              <Typography.Text copyable={{ text: queryId }} style={{ fontFamily: monoFont }}>
                {queryId}
              </Typography.Text>
            </Space>
            <Table
              rowKey="id"
              loading={userQuery.isLoading}
              columns={columns}
              dataSource={userQuery.data?.list ?? []}
              pagination={false}
              locale={{
                emptyText: (
                  <Empty
                    description="该用户暂无权益，可用「发放权益」手动补偿"
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                  />
                ),
              }}
            />
          </>
        ) : (
          <Empty
            image={Empty.PRESENTED_IMAGE_SIMPLE}
            description="先搜索或粘贴用户 ID，再查看与调整权益"
          />
        )}
      </Card>

      <Modal
        open={open}
        title="发放权益"
        onCancel={() => setOpen(false)}
        onOk={() => form.submit()}
        confirmLoading={grantMutation.isPending}
        forceRender
      >
        <Form
          form={form}
          layout="vertical"
          initialValues={{ mode: 'plan', days: 30 }}
          onFinish={(values) => grantMutation.mutate(values)}
        >
          <Form.Item name="mode" label="发放方式">
            <Radio.Group
              options={[
                { value: 'plan', label: '按套餐发放' },
                { value: 'entitlement', label: '按权益发放' },
              ]}
            />
          </Form.Item>

          {mode === 'entitlement' ? (
            <>
              <Form.Item
                name="entitlement_key"
                label="权益"
                rules={[{ required: true, message: '请选择权益' }]}
              >
                <Select
                  options={(entitlementsQuery.data?.list ?? []).map((item) => ({
                    value: item.key,
                    label: `${item.name}（${item.key}）`,
                  }))}
                />
              </Form.Item>
              <Form.Item
                name="days"
                label="天数"
                rules={[{ required: true, message: '请输入天数' }]}
              >
                <InputNumber min={1} max={36500} style={{ width: '100%' }} />
              </Form.Item>
            </>
          ) : (
            <Form.Item
              name="plan_key"
              label="套餐"
              rules={[{ required: true, message: '请选择套餐' }]}
            >
              <Select
                options={(plansQuery.data?.list ?? []).map((plan) => ({
                  value: plan.plan_key,
                  label: plan.name,
                }))}
              />
            </Form.Item>
          )}

          <Form.Item name="remark" label="备注">
            <Input.TextArea rows={2} maxLength={200} placeholder="补偿原因等" />
          </Form.Item>
        </Form>
      </Modal>
    </PageContainer>
  );
}
