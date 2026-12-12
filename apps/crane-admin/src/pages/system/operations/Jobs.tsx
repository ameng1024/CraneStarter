import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Form,
  InputNumber,
  Modal,
  Popconfirm,
  Select,
  Space,
  Switch,
  Table,
  Tag,
} from 'antd';
import dayjs from 'dayjs';
import { useState } from 'react';
import { QueryState } from '@/components/QueryState';
import { api } from '@/services/crane/http';

type Job = {
  key: string;
  name: string;
  enabled: boolean;
  minutes: number;
  retries: number;
  last_run?: string;
  next_run?: string;
  finished_24h?: number;
  failed_24h?: number;
  interrupted_24h?: number;
  status: string;
};
type Run = {
  id: number;
  key: string;
  trigger: string;
  started_at: string;
  status: string;
  attempts: number;
  duration_ms: number;
  detail: string;
};
const base = '/api/v1/system/operations';
const date = (value?: string) =>
  value ? dayjs(value).format('YYYY-MM-DD HH:mm:ss') : '—';
const statuses: Record<string, string> = {
  success: '成功',
  failed: '失败',
  interrupted: '已中断',
  running: '执行中',
};
function status(value: string) {
  return (
    <Tag
      color={
        value === 'success'
          ? 'green'
          : value === 'failed'
            ? 'red'
            : value === 'running'
              ? 'blue'
              : undefined
      }
    >
      {statuses[value] ?? '未运行'}
    </Tag>
  );
}
export default function Jobs() {
  const client = useQueryClient();
  const { message } = App.useApp();
  const [edit, setEdit] = useState<Job>();
  const [filter, setFilter] = useState<string>();
  const [failed, setFailed] = useState(
    () => new URLSearchParams(window.location.search).get('failed') === '1',
  );
  const jobs = useQuery({
    queryKey: ['operations', 'jobs'],
    queryFn: () => api<Job[]>(`${base}/jobs`),
    refetchInterval: 10000,
  });
  const runs = useQuery({
    queryKey: ['operations', 'runs', filter, failed],
    queryFn: () =>
      api<Run[]>(`${base}/runs`, { params: { key: filter, failed } }),
    refetchInterval: 10000,
  });
  const refresh = () => client.invalidateQueries({ queryKey: ['operations'] });
  const change = useMutation({
    mutationFn: ({ key, data }: { key: string; data?: Partial<Job> }) =>
      api(`${base}/jobs/${key}${data ? '' : '/run'}`, {
        method: data ? 'PUT' : 'POST',
        data,
      }),
    onSuccess: (_, v) => {
      message.success(v.data ? '调度设置已保存' : '任务已启动');
      setEdit(undefined);
      void refresh();
    },
    onError: (e) => message.error(e.message),
  });
  return (
    <PageContainer
      subTitle="单机执行，同一任务不会并发运行"
      extra={<Button onClick={() => void refresh()}>刷新</Button>}
    >
      <Card title="任务列表">
        <QueryState label="任务列表" query={jobs}>
          <Table<Job>
            rowKey="key"
            dataSource={jobs.data}
            pagination={false}
            scroll={{ x: 1160 }}
            columns={[
              { title: '任务', dataIndex: 'name' },
              {
                title: '自动调度',
                render: (_, row) => (
                  <Tag color={row.enabled ? 'green' : undefined}>
                    {row.enabled ? `每 ${row.minutes} 分钟` : '已暂停'}
                  </Tag>
                ),
              },
              { title: '重试上限', dataIndex: 'retries' },
              { title: '上次启动', dataIndex: 'last_run', render: date },
              {
                title: '下次自动执行',
                render: (_, job) => {
                  if (!job.enabled) return '已暂停';
                  if (!job.next_run) return job.last_run ? '—' : '等待调度';
                  if (dayjs(job.next_run).valueOf() <= Date.now())
                    return job.status === 'running' ? '本次结束后' : '等待调度';
                  return date(job.next_run);
                },
              },
              {
                title: '近 24 小时 · 成功 / 失败 / 中断',
                render: (_, job) =>
                  job.finished_24h === undefined
                    ? '—'
                    : [
                        job.finished_24h -
                          (job.failed_24h ?? 0) -
                          (job.interrupted_24h ?? 0),
                        job.failed_24h ?? 0,
                        job.interrupted_24h ?? 0,
                      ].join(' / '),
              },
              { title: '结果', dataIndex: 'status', render: status },
              {
                title: '操作',
                render: (_, row) => (
                  <Space>
                    <Button size="small" onClick={() => setEdit(row)}>
                      设置
                    </Button>
                    <Popconfirm
                      title={`立即执行「${row.name}」？`}
                      onConfirm={() => change.mutate({ key: row.key })}
                    >
                      <Button
                        size="small"
                        disabled={row.status === 'running' || change.isPending}
                      >
                        立即执行
                      </Button>
                    </Popconfirm>
                    <Button
                      size="small"
                      type="link"
                      onClick={() => setFilter(row.key)}
                    >
                      记录
                    </Button>
                  </Space>
                ),
              },
            ]}
          />
        </QueryState>
      </Card>
      <Card
        style={{ marginTop: 16 }}
        title="执行记录 · 最近 200 条"
        extra={
          <Space>
            <Select
              allowClear
              placeholder="全部任务"
              style={{ width: 220 }}
              value={filter}
              onChange={setFilter}
              options={jobs.data?.map((j) => ({ label: j.name, value: j.key }))}
            />
            <Switch
              aria-label="仅看异常"
              checked={failed}
              onChange={setFailed}
            />
            仅看异常
          </Space>
        }
      >
        <QueryState label="执行记录" query={runs}>
          <Table<Run>
            rowKey="id"
            dataSource={runs.data}
            scroll={{ x: 880 }}
            columns={[
              { title: '编号', dataIndex: 'id' },
              {
                title: '任务',
                render: (_, r) =>
                  jobs.data?.find((j) => j.key === r.key)?.name ?? r.key,
              },
              { title: '启动时间', dataIndex: 'started_at', render: date },
              {
                title: '来源',
                render: (_, r) => (r.trigger === 'manual' ? '手动' : '定时'),
              },
              { title: '结果', dataIndex: 'status', render: status },
              { title: '尝试次数', dataIndex: 'attempts' },
              { title: '耗时 (ms)', dataIndex: 'duration_ms' },
              { title: '说明', dataIndex: 'detail' },
            ]}
          />
        </QueryState>
      </Card>
      {edit && (
        <Modal
          open
          title={edit.name}
          onCancel={() => setEdit(undefined)}
          footer={null}
        >
          <Form
            layout="vertical"
            initialValues={edit}
            onFinish={(data) => change.mutate({ key: edit.key, data })}
          >
            <Form.Item
              name="enabled"
              label="自动调度"
              valuePropName="checked"
              extra="暂停会停止后续自动执行，正在运行的任务会继续。"
            >
              <Switch />
            </Form.Item>
            <Form.Item
              name="minutes"
              label="间隔（分钟）"
              rules={[{ required: true }]}
            >
              <InputNumber min={1} max={1440} precision={0} />
            </Form.Item>
            <Form.Item
              name="retries"
              label="失败后重试次数"
              rules={[{ required: true }]}
            >
              <InputNumber min={0} max={3} precision={0} />
            </Form.Item>
            <Button type="primary" htmlType="submit" loading={change.isPending}>
              保存设置
            </Button>
          </Form>
        </Modal>
      )}
    </PageContainer>
  );
}
