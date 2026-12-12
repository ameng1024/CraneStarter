import {
  AndroidOutlined,
  AppleOutlined,
  DownloadOutlined,
  GlobalOutlined,
  HarmonyOSOutlined,
  ReloadOutlined,
  ThunderboltOutlined,
} from '@ant-design/icons';
import { Area } from '@ant-design/plots';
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
  Input,
  Popconfirm,
  Row,
  Select,
  Space,
  Statistic,
  Switch,
  Table,
  Tag,
  Tooltip,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import dayjs from 'dayjs';
import relativeTime from 'dayjs/plugin/relativeTime';
import type { FC } from 'react';
import { useState } from 'react';
import {
  cleanupPresence,
  getPresenceHistory,
  getPresenceStats,
  kickDevice,
  listOnline,
  type OnlineListParams,
  type PresencePlatform,
  type PresenceSession,
} from '@/services/crane/presence';

dayjs.extend(relativeTime);

const { Text } = Typography;

const REFRESH_MS = 15_000;

const PLATFORM_META: Record<
  PresencePlatform,
  { label: string; color: string; icon?: React.ReactNode }
> = {
  ios: { label: 'iOS', color: 'blue', icon: <AppleOutlined /> },
  android: { label: 'Android', color: 'green', icon: <AndroidOutlined /> },
  web: { label: 'Web', color: 'geekblue', icon: <GlobalOutlined /> },
  harmony: { label: '鸿蒙', color: 'cyan', icon: <HarmonyOSOutlined /> },
  macos: { label: 'macOS', color: 'purple', icon: <AppleOutlined /> },
  windows: { label: 'Windows', color: 'orange' },
};

const PLATFORM_OPTIONS = (
  Object.keys(PLATFORM_META) as PresencePlatform[]
).map((platform) => ({
  value: platform,
  label: PLATFORM_META[platform].label,
}));

const csvCell = (value: unknown) => {
  const text = value === null || value === undefined ? '' : String(value);
  return `"${text.replace(/"/g, '""')}"`;
};

const OnlineUsers: FC = () => {
  const { message } = App.useApp();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [platform, setPlatform] = useState<PresencePlatform | undefined>();
  const [appVersion, setAppVersion] = useState('');
  const [userId, setUserId] = useState('');
  const [keyword, setKeyword] = useState('');
  const [autoRefresh, setAutoRefresh] = useState(true);

  const params: OnlineListParams = {
    platform,
    app_version: appVersion,
    user_id: userId,
    keyword,
    page,
    pageSize,
  };

  const listQuery = useQuery({
    queryKey: ['presence-online', params],
    queryFn: () => listOnline(params),
    refetchInterval: autoRefresh ? REFRESH_MS : false,
    refetchIntervalInBackground: false,
  });

  const historyQuery = useQuery({
    queryKey: ['presence-history', 24],
    queryFn: () => getPresenceHistory(24),
    // 服务端每半小时采一个点，这里 1 分钟拉一次足够，不必跟着 15 秒轮询
    refetchInterval: autoRefresh ? 60_000 : false,
    refetchIntervalInBackground: false,
  });

  const statsQuery = useQuery({
    queryKey: ['presence-stats'],
    queryFn: getPresenceStats,
    refetchInterval: autoRefresh ? REFRESH_MS : false,
    refetchIntervalInBackground: false,
  });

  const kickMutation = useMutation({
    mutationFn: (record: PresenceSession) =>
      kickDevice(record.user_id, record.device_id),
    onSuccess: (_data, record) => {
      message.success(`已强制下线：用户 ${record.user_id}`);
      queryClient.invalidateQueries({ queryKey: ['presence-online'] });
      queryClient.invalidateQueries({ queryKey: ['presence-stats'] });
    },
    onError: (err: Error) => message.error(err.message || '强制下线失败'),
  });

  const cleanupMutation = useMutation({
    mutationFn: cleanupPresence,
    onSuccess: (res) => {
      message.success(`索引清理完成，移除 ${res.removed} 条残留`);
      refresh();
    },
    onError: (err: Error) => message.error(err.message || '清理失败'),
  });

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['presence-online'] });
    queryClient.invalidateQueries({ queryKey: ['presence-stats'] });
    queryClient.invalidateQueries({ queryKey: ['presence-history'] });
  };

  const rows = listQuery.data?.items ?? [];
  const stats = statsQuery.data;

  const history = historyQuery.data?.points ?? [];
  const historyChart = history.map((point) => ({
    time: dayjs(point.at).format('MM-DD HH:mm'),
    online: point.total,
  }));
  const peak = history.reduce((max, point) => Math.max(max, point.total), 0);
  const latest = history.length ? history[history.length - 1].total : 0;

  const areaConfig = {
    data: historyChart,
    xField: 'time',
    yField: 'online',
    height: 240,
    shapeField: 'smooth',
    style: {
      fill: 'linear-gradient(-90deg, rgba(22,119,255,0.32) 0%, rgba(22,119,255,0.02) 100%)',
    },
    line: { style: { stroke: '#1677ff', lineWidth: 2 } },
    axis: {
      x: {
        // 采样是半点与整点交替，标签只保留整点，横向排列不旋转
        tickFilter: (value: string) => String(value).endsWith(':00'),
        labelFormatter: (value: string) => String(value).slice(-5),
        labelAutoRotate: false,
        labelAutoHide: false,
      },
      y: { tickCount: 4 },
    },
    animate: false,
  };

  const exportCsv = () => {
    const header = [
      '用户ID',
      '设备ID',
      '平台',
      'App版本',
      '系统版本',
      '渠道',
      'IP',
      '最后活跃',
      '过期时间',
    ];
    const lines = rows.map((row) =>
      [
        row.user_id,
        row.device_id,
        PLATFORM_META[row.platform]?.label ?? row.platform,
        row.app_version,
        row.os_version,
        row.channel,
        row.ip,
        row.last_seen_at ? dayjs(row.last_seen_at).format('YYYY-MM-DD HH:mm:ss') : '',
        row.expire_at ? dayjs(row.expire_at).format('YYYY-MM-DD HH:mm:ss') : '',
      ]
        .map(csvCell)
        .join(','),
    );
    const blob = new Blob([`\uFEFF${[header.join(','), ...lines].join('\n')}`], {
      type: 'text/csv;charset=utf-8;',
    });
    const url = URL.createObjectURL(blob);
    const link = document.createElement('a');
    link.href = url;
    link.download = `在线用户_${dayjs().format('YYYYMMDD_HHmmss')}.csv`;
    link.click();
    URL.revokeObjectURL(url);
  };

  const columns: ColumnsType<PresenceSession> = [
    {
      title: '用户',
      dataIndex: 'user_id',
      width: 230,
      render: (value: string) => (
        <Space size={4}>
          <Text copyable={{ text: value }} style={{ fontFamily: 'monospace' }}>
            {value}
          </Text>
        </Space>
      ),
    },
    {
      title: '设备',
      dataIndex: 'device_id',
      width: 180,
      render: (value: string) => (
        <Text copyable={{ text: value }} style={{ fontFamily: 'monospace' }}>
          {value.length > 16 ? `${value.slice(0, 16)}…` : value}
        </Text>
      ),
    },
    {
      title: '平台',
      dataIndex: 'platform',
      width: 110,
      render: (value: PresencePlatform) => {
        const meta = PLATFORM_META[value];
        return (
          <Tag color={meta?.color ?? 'default'} icon={meta?.icon}>
            {meta?.label ?? value}
          </Tag>
        );
      },
    },
    { title: 'App 版本', dataIndex: 'app_version', width: 110, render: (v?: string) => v || '—' },
    { title: '系统版本', dataIndex: 'os_version', width: 120, render: (v?: string) => v || '—' },
    { title: '渠道', dataIndex: 'channel', width: 100, render: (v?: string) => v || '—' },
    { title: 'IP', dataIndex: 'ip', width: 130, render: (v?: string) => v || '—' },
    {
      title: '最后活跃',
      dataIndex: 'last_seen_at',
      width: 140,
      render: (value?: string) =>
        value ? (
          <Tooltip title={dayjs(value).format('YYYY-MM-DD HH:mm:ss')}>
            {dayjs(value).fromNow()}
          </Tooltip>
        ) : (
          '—'
        ),
    },
    {
      title: '操作',
      key: 'action',
      width: 100,
      fixed: 'right',
      render: (_: unknown, record: PresenceSession) => (
        <Popconfirm
          title="强制该设备下线？"
          description="客户端下一次心跳前会被判定为离线。"
          okText="下线"
          cancelText="取消"
          onConfirm={() => kickMutation.mutate(record)}
        >
          <Button type="link" danger size="small">
            强制下线
          </Button>
        </Popconfirm>
      ),
    },
  ];

  const onlineTotal = stats?.total ?? '暂不可用';

  return (
    <PageContainer
      header={{ title: '在线用户', subTitle: '实时在线设备，15 秒自动刷新' }}
      extra={[
        <Space key="ops" size={8}>
          <Tooltip title="标签页不可见时自动暂停轮询">
            <Space size={4}>
              <Text type="secondary">自动刷新</Text>
              <Switch size="small" checked={autoRefresh} onChange={setAutoRefresh} />
            </Space>
          </Tooltip>
          <Button icon={<DownloadOutlined />} onClick={exportCsv} disabled={!rows.length}>
            导出当前页
          </Button>
          <Popconfirm
            title="清理索引残留？"
            description="只清 Redis 里已过期会话的索引，不影响在线用户。"
            okText="清理"
            cancelText="取消"
            onConfirm={() => cleanupMutation.mutate()}
          >
            <Button icon={<ThunderboltOutlined />} loading={cleanupMutation.isPending}>
              清理索引
            </Button>
          </Popconfirm>
          <Button icon={<ReloadOutlined />} onClick={refresh} loading={listQuery.isFetching}>
            刷新
          </Button>
        </Space>,
      ]}
    >
      <QueryState label="在线统计" query={statsQuery}>
        <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
          <Col xs={12} sm={12} md={6} lg={5}>
            <Card variant="borderless">
              <Statistic title="在线会话" value={onlineTotal} suffix={stats ? "个" : undefined} />
            </Card>
          </Col>
          <Col xs={12} sm={12} md={6} lg={5}>
            <Card variant="borderless">
              <Statistic
                title="iOS"
                value={stats ? (stats.by_platform.ios ?? 0) : '—'}
                prefix={<AppleOutlined />}
              />
            </Card>
          </Col>
          <Col xs={12} sm={12} md={6} lg={5}>
            <Card variant="borderless">
              <Statistic
                title="Android"
                value={stats ? (stats.by_platform.android ?? 0) : '—'}
                prefix={<AndroidOutlined />}
              />
            </Card>
          </Col>
          <Col xs={12} sm={12} md={6} lg={5}>
            <Card variant="borderless">
              <Statistic
                title="Web"
                value={stats ? (stats.by_platform.web ?? 0) : '—'}
                prefix={<GlobalOutlined />}
              />
            </Card>
          </Col>
          <Col xs={12} sm={12} md={6} lg={4}>
            <Card variant="borderless">
              <Statistic
                title="鸿蒙"
                value={stats ? (stats.by_platform.harmony ?? 0) : '—'}
                prefix={<HarmonyOSOutlined />}
              />
            </Card>
          </Col>
        </Row>
      </QueryState>

      <Card
        variant="borderless"
        style={{ marginBottom: 16 }}
        title="24 小时在线会话"
        extra={
          <Space size={16}>
            <Text type="secondary">每半小时整点采样</Text>
            <Text type="secondary">峰值 {history.length ? peak : '—'}</Text>
            <Text type="secondary">最近 {history.length ? latest : '—'}</Text>
          </Space>
        }
      >
        <QueryState label="在线趋势" query={historyQuery}>
          {historyChart.length >= 2 ? (
            <Area {...areaConfig} />
          ) : (
            <Empty
              image={Empty.PRESENTED_IMAGE_SIMPLE}
              description={
                historyQuery.isFetching
                  ? '正在加载曲线…'
                  : '采样在整点与半点落点，曲线会随采样逐步成形'
              }
            />
          )}
        </QueryState>
      </Card>

      {stats && stats.by_version.length > 0 && (
        <Card variant="borderless" style={{ marginBottom: 16 }}>
          <Space size={[8, 8]} wrap>
            <Text type="secondary">
              {stats.versions_truncated ? '版本分布（仅统计部分在线会话）' : '版本分布'}
            </Text>
            {stats.by_version.slice(0, 10).map((item) => (
              <Tag key={`${item.platform}-${item.version}`}>
                {PLATFORM_META[item.platform]?.label ?? item.platform} {item.version} ×{' '}
                {item.count}
              </Tag>
            ))}
          </Space>
        </Card>
      )}

      {listQuery.data?.truncated && (
        <Alert
          type="warning"
          showIcon
          style={{ marginBottom: 16 }}
          title="在线会话超过单次扫描上限（5000），当前列表只显示部分会话。平台统计包含全部在线会话。"
        />
      )}

      <Card variant="borderless">
        <Space size={8} wrap style={{ marginBottom: 16 }}>
          <Select
            allowClear
            placeholder="平台"
            style={{ width: 120 }}
            options={PLATFORM_OPTIONS}
            value={platform}
            onChange={(value) => {
              setPlatform(value);
              setPage(1);
            }}
          />
          <Input
            allowClear
            placeholder="App 版本前缀，如 1.2."
            style={{ width: 180 }}
            value={appVersion}
            onChange={(event) => {
              setAppVersion(event.target.value);
              setPage(1);
            }}
          />
          <Input
            allowClear
            placeholder="用户 ID"
            style={{ width: 240 }}
            value={userId}
            onChange={(event) => {
              setUserId(event.target.value);
              setPage(1);
            }}
          />
          <Input
            allowClear
            placeholder="设备 ID 关键字"
            style={{ width: 180 }}
            value={keyword}
            onChange={(event) => {
              setKeyword(event.target.value);
              setPage(1);
            }}
          />
        </Space>

        <QueryState label="在线列表" query={listQuery}>
          <Table<PresenceSession>
            rowKey={(record) => `${record.user_id}:${record.device_id}`}
            size="middle"
            loading={listQuery.isFetching}
            columns={columns}
            dataSource={rows}
            scroll={{ x: 1300 }}
            locale={{
              emptyText: (
                <Empty
                  description="当前没有在线的设备"
                  image={Empty.PRESENTED_IMAGE_SIMPLE}
                />
              ),
            }}
            pagination={{
              current: page,
              pageSize,
              total: listQuery.data?.total ?? 0,
              showSizeChanger: true,
              showTotal: (count) => `共 ${count} 个在线会话`,
              onChange: (nextPage, nextPageSize) => {
                setPage(nextPage);
                setPageSize(nextPageSize);
              },
            }}
          />
        </QueryState>
      </Card>
    </PageContainer>
  );
};

export default OnlineUsers;
