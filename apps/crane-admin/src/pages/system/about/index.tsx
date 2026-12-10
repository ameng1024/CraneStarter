import { ReloadOutlined } from '@ant-design/icons';
import { Line } from '@ant-design/plots';
import { PageContainer } from '@ant-design/pro-components';
import { useQuery } from '@tanstack/react-query';
import { useIntl } from '@umijs/max';
import {
  Alert,
  Button,
  Card,
  Descriptions,
  Progress,
  Statistic,
  Typography,
} from 'antd';
import dayjs from 'dayjs';
import { getSystemOverview, type SystemOverview } from './service';

const resourceThreshold = 85;
const diskThreshold = 90;

const formatCapacity = (usage: SystemOverview['disk']) => {
  if (!usage) return '容量暂不可用';
  const gib = 1024 ** 3;
  return `${(usage.used_bytes / gib).toFixed(1)} / ${(usage.total_bytes / gib).toFixed(1)} GiB`;
};

const formatUptime = (seconds: number | null) => {
  if (seconds === null) return '—';
  const days = Math.floor(seconds / 86400);
  const hours = Math.floor((seconds % 86400) / 3600);
  const minutes = Math.floor((seconds % 3600) / 60);
  return `${days ? `${days} 天 ` : ''}${hours} 小时 ${minutes} 分钟`;
};

const TrendCard = ({
  title,
  metric,
  history,
  detail,
}: {
  title: string;
  metric: 'cpu_percent' | 'memory_percent';
  history: SystemOverview['history'];
  detail: string;
}) => {
  const current = history.at(-1)?.[metric];
  const points = history.map((point) => ({
    time: Date.parse(point.at),
    percent: point[metric],
  }));
  const hasTrend = points.filter(({ percent }) => percent !== null).length >= 2;

  return (
    <Card title={title} className="min-w-0">
      <Statistic
        value={current ?? '—'}
        precision={1}
        suffix={current != null ? '%' : undefined}
      />
      <Typography.Text type="secondary">{detail}</Typography.Text>
      <div className="mt-4">
        {hasTrend ? (
          <Line
            data={points}
            xField="time"
            yField="percent"
            height={180}
            style={{ lineWidth: 2 }}
            scale={{ x: { type: 'time' }, y: { domain: [0, 100] } }}
            axis={{
              x: {
                title: false,
                tickCount: 4,
                labelAutoRotate: false,
                labelAutoHide: true,
                labelFormatter: (value: number) =>
                  dayjs(value).format('HH:mm:ss'),
              },
              y: {
                title: false,
                tickCount: 5,
                labelFormatter: (value: number) => `${value}%`,
              },
            }}
            tooltip={{
              title: ({ time }: (typeof points)[number]) =>
                dayjs(time).format('HH:mm:ss'),
              items: [
                {
                  channel: 'y',
                  name: title,
                  valueFormatter: (value: number | null) =>
                    value == null ? '—' : `${value.toFixed(1)}%`,
                },
              ],
            }}
            animate={false}
          />
        ) : (
          <div className="grid h-[180px] place-items-center">
            <Typography.Text type="secondary">
              {current != null ? '正在积累趋势数据' : '暂未采集到数据'}
            </Typography.Text>
          </div>
        )}
      </div>
    </Card>
  );
};

const SystemAbout = () => {
  const { formatMessage } = useIntl();
  const { data, isFetching, isLoading, isError, refetch } = useQuery({
    queryKey: ['system-overview'],
    queryFn: ({ signal }) => getSystemOverview(signal),
    refetchInterval: (query) =>
      (query.state.data?.sample_interval_seconds ?? 15) * 1000,
    retry: false,
  });

  const latest = data?.history.at(-1);
  const resources = [
    { label: 'CPU', value: latest?.cpu_percent, threshold: resourceThreshold },
    {
      label: '内存',
      value: latest?.memory_percent,
      threshold: resourceThreshold,
    },
    { label: '磁盘', value: data?.disk?.percent, threshold: diskThreshold },
  ];
  const highUsage = resources.filter(
    ({ value, threshold }) => value != null && value >= threshold,
  );
  const unavailable = resources.filter(({ value }) => value == null);

  return (
    <PageContainer
      title={formatMessage({
        id: 'menu.system.about',
        defaultMessage: '关于系统',
      })}
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined aria-hidden />}
          loading={isFetching}
          onClick={() => void refetch()}
        >
          刷新
        </Button>,
      ]}
    >
      <div className="grid gap-4">
        {isLoading && <Card loading />}
        {isError && (
          <Alert
            type="error"
            showIcon
            title="主机状态读取失败"
            description={data ? '当前显示上一次取得的数据。' : '请刷新后重试。'}
          />
        )}
        {data && (
          <>
            {!isError && (
              <Alert
                type={
                  highUsage.length || unavailable.length ? 'warning' : 'success'
                }
                showIcon
                title={
                  highUsage.length
                    ? '资源使用率偏高'
                    : unavailable.length
                      ? '部分资源数据暂不可用'
                      : '资源使用正常'
                }
                description={
                  [
                    ...highUsage.map(
                      ({ label, value, threshold }) =>
                        `${label} ${value?.toFixed(1)}%（告警阈值 ${threshold}%）`,
                    ),
                    ...unavailable.map(({ label }) => `${label}暂未采集到数据`),
                  ].join('，') || undefined
                }
              />
            )}
            <Typography.Text type="secondary">
              每 {data.sample_interval_seconds} 秒采样，保留最近约 15 分钟
              {latest && ` · 最后采样 ${dayjs(latest.at).format('HH:mm:ss')}`}
            </Typography.Text>
            <div className="grid grid-cols-1 gap-4 lg:grid-cols-2">
              <TrendCard
                title="CPU 趋势"
                metric="cpu_percent"
                history={data.history}
                detail={
                  data.logical_cpus > 0
                    ? `${data.logical_cpus} 个逻辑核心`
                    : '核心数暂不可用'
                }
              />
              <TrendCard
                title="内存趋势"
                metric="memory_percent"
                history={data.history}
                detail={formatCapacity(data.memory)}
              />
              <Card title="根文件系统（/）">
                {data.disk && (
                  <Progress
                    percent={Number(data.disk.percent.toFixed(1))}
                    status={
                      data.disk.percent >= diskThreshold
                        ? 'exception'
                        : 'normal'
                    }
                  />
                )}
                <Typography.Text type="secondary">
                  {formatCapacity(data.disk)}
                </Typography.Text>
              </Card>
              <Card title="主机信息">
                <Descriptions
                  column={1}
                  size="small"
                  items={[
                    {
                      key: 'hostname',
                      label: '服务主机名',
                      children: data.hostname || '—',
                    },
                    {
                      key: 'os',
                      label: '系统 / 架构',
                      children: `${data.os} / ${data.arch}`,
                    },
                    {
                      key: 'uptime',
                      label: '系统运行时长',
                      children: formatUptime(data.uptime_seconds),
                    },
                  ]}
                />
              </Card>
            </div>
          </>
        )}
      </div>
    </PageContainer>
  );
};

export default SystemAbout;
