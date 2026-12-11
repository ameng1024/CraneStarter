import { ReloadOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useQuery } from '@tanstack/react-query';
import {
  Alert,
  Button,
  Card,
  DatePicker,
  Descriptions,
  Drawer,
  Input,
  Select,
  Space,
  Table,
  Tag,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import type { Dayjs } from 'dayjs';
import dayjs from 'dayjs';
import { useState } from 'react';
import {
  listAuditLogs,
  type AuditAction,
  type AuditLog,
} from '@/services/crane/audit';

const { Text } = Typography;
const { RangePicker } = DatePicker;

const ACTION_META: Record<AuditAction, { label: string; color: string }> = {
  create: { label: '新增', color: 'green' },
  update: { label: '修改', color: 'blue' },
  delete: { label: '删除', color: 'red' },
  login: { label: '登录', color: 'purple' },
  other: { label: '其他', color: 'default' },
};

const MODULE_LABELS: Record<string, string> = {
  'system.users': '用户管理',
  users: '用户管理',
  'system.audit': '操作审计',
  'system.roles': '角色权限',
  'system.dict': '数据字典',
  'system.media': '媒体素材',
  'system.settings': '站点与版本',
  auth: '登录',
  content: '内容管理',
  membership: '会员管理',
  presence: '在线用户',
  messages: '消息中心',
  ai: 'AI 助手',
};

const moduleLabel = (module: string) => MODULE_LABELS[module] || module;

const prettyBody = (body: string) => {
  if (!body) return '（无请求体）';
  try {
    return JSON.stringify(JSON.parse(body), null, 2);
  } catch {
    return body;
  }
};

const AuditLogs = () => {
  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [module, setModule] = useState<string | undefined>();
  const [action, setAction] = useState<AuditAction | undefined>();
  const [actor, setActor] = useState('');
  const [keyword, setKeyword] = useState('');
  const [range, setRange] = useState<[Dayjs, Dayjs] | null>(null);
  const [detail, setDetail] = useState<AuditLog | undefined>();

  const params = {
    page,
    pageSize,
    module,
    action,
    actor: actor || undefined,
    keyword: keyword || undefined,
    start: range?.[0]?.format('YYYY-MM-DD'),
    end: range?.[1]?.format('YYYY-MM-DD'),
  };

  const { data, isLoading, isFetching, isError, error, refetch } = useQuery({
    queryKey: ['audit-logs', params],
    queryFn: () => listAuditLogs(params),
  });

  const columns: ColumnsType<AuditLog> = [
    {
      title: '时间',
      dataIndex: 'created_at',
      width: 170,
      render: (value: string) => dayjs(value).format('YYYY-MM-DD HH:mm:ss'),
    },
    {
      title: '操作人',
      dataIndex: 'actor_name',
      width: 150,
      render: (value: string, record) => (
        <Space direction="vertical" size={0}>
          <Text strong>{value || '—'}</Text>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {record.ip || '—'}
          </Text>
        </Space>
      ),
    },
    {
      title: '模块',
      dataIndex: 'module',
      width: 120,
      render: (value: string) => <Tag>{moduleLabel(value)}</Tag>,
    },
    {
      title: '动作',
      dataIndex: 'action',
      width: 90,
      render: (value: AuditAction) => {
        const meta = ACTION_META[value];
        return <Tag color={meta?.color}>{meta?.label ?? value}</Tag>;
      },
    },
    {
      title: '请求',
      dataIndex: 'path',
      ellipsis: true,
      render: (value: string, record) => (
        <Text style={{ fontFamily: 'monospace', fontSize: 12 }}>
          {record.method} {value.replace('/api/v1', '')}
        </Text>
      ),
    },
    {
      title: '结果',
      dataIndex: 'success',
      width: 90,
      render: (value: boolean, record) =>
        value ? (
          <Tag color="green">成功</Tag>
        ) : (
          <Tag color="red">失败 {record.status_code}</Tag>
        ),
    },
    {
      title: '耗时',
      dataIndex: 'duration_ms',
      width: 90,
      render: (value: number) => `${value} ms`,
    },
    {
      title: '操作',
      key: 'action',
      width: 90,
      render: (_, record) => (
        <Button type="link" size="small" onClick={() => setDetail(record)}>
          详情
        </Button>
      ),
    },
  ];

  return (
    <PageContainer
      header={{
        title: '操作审计',
        subTitle: '后台写操作与登录记录，只记动作不记读请求',
      }}
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          loading={isFetching}
          onClick={() => refetch()}
        >
          刷新
        </Button>,
      ]}
    >
      <Card variant="borderless" style={{ marginBottom: 16 }}>
        <Space size={8} wrap>
          <Select
            allowClear
            placeholder="模块"
            style={{ width: 150 }}
            value={module}
            onChange={(value) => {
              setModule(value);
              setPage(1);
            }}
            options={(data?.modules ?? []).map((item) => ({
              label: moduleLabel(item),
              value: item,
            }))}
          />
          <Select
            allowClear
            placeholder="动作"
            style={{ width: 120 }}
            value={action}
            onChange={(value) => {
              setAction(value);
              setPage(1);
            }}
            options={Object.entries(ACTION_META).map(([value, meta]) => ({
              label: meta.label,
              value,
            }))}
          />
          <Input
            allowClear
            placeholder="操作人"
            style={{ width: 160 }}
            value={actor}
            onChange={(event) => {
              setActor(event.target.value);
              setPage(1);
            }}
          />
          <Input
            allowClear
            placeholder="路径或请求体关键字"
            style={{ width: 220 }}
            value={keyword}
            onChange={(event) => {
              setKeyword(event.target.value);
              setPage(1);
            }}
          />
          <RangePicker
            value={range}
            onChange={(value) => {
              setRange(value as [Dayjs, Dayjs] | null);
              setPage(1);
            }}
          />
        </Space>
      </Card>

      {isError && (
        <Alert
          type="error"
          showIcon
          style={{ marginBottom: 16 }}
          message="审计日志加载失败"
          description={(error as Error)?.message}
        />
      )}

      <Card variant="borderless">
        <Table<AuditLog>
          rowKey="id"
          size="middle"
          loading={isLoading}
          columns={columns}
          dataSource={data?.list ?? []}
          scroll={{ x: 1100 }}
          pagination={{
            current: page,
            pageSize,
            total: data?.total ?? 0,
            showSizeChanger: true,
            showTotal: (count) => `共 ${count} 条`,
            onChange: (nextPage, nextPageSize) => {
              setPage(nextPage);
              setPageSize(nextPageSize);
            },
          }}
        />
      </Card>

      <Drawer
        title="审计详情"
        width={520}
        open={Boolean(detail)}
        onClose={() => setDetail(undefined)}
      >
        {detail && (
          <Space direction="vertical" size={16} style={{ width: '100%' }}>
            <Descriptions column={1} size="small" bordered>
              <Descriptions.Item label="时间">
                {dayjs(detail.created_at).format('YYYY-MM-DD HH:mm:ss')}
              </Descriptions.Item>
              <Descriptions.Item label="操作人">
                {detail.actor_name || '—'}（{detail.actor_id || '—'}）
              </Descriptions.Item>
              <Descriptions.Item label="模块">
                {moduleLabel(detail.module)}
              </Descriptions.Item>
              <Descriptions.Item label="动作">
                {ACTION_META[detail.action]?.label ?? detail.action}
              </Descriptions.Item>
              <Descriptions.Item label="请求">
                {detail.method} {detail.path}
              </Descriptions.Item>
              <Descriptions.Item label="结果">
                {detail.success ? '成功' : `失败（${detail.status_code}）`} ·{' '}
                {detail.duration_ms} ms
              </Descriptions.Item>
              <Descriptions.Item label="IP / UA">
                {detail.ip}
                <br />
                <Text type="secondary" style={{ fontSize: 12 }}>
                  {detail.user_agent || '—'}
                </Text>
              </Descriptions.Item>
            </Descriptions>
            <div>
              <Text type="secondary">请求体（密码类字段已脱敏）</Text>
              <pre
                style={{
                  background: 'rgba(0,0,0,0.04)',
                  padding: 12,
                  borderRadius: 8,
                  maxHeight: 360,
                  overflow: 'auto',
                  fontSize: 12,
                  marginTop: 8,
                }}
              >
                {prettyBody(detail.body)}
              </pre>
            </div>
          </Space>
        )}
      </Drawer>
    </PageContainer>
  );
};

export default AuditLogs;
