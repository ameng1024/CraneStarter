import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Form,
  Input,
  InputNumber,
  Modal,
  Table,
  Tag,
} from 'antd';
import dayjs from 'dayjs';
import { useState } from 'react';
import { QueryState } from '@/components/QueryState';
import { api } from '@/services/crane/http';

type Policy = {
  cpu: number;
  memory: number;
  disk: number;
  samples: number;
  email: string;
};
type Event = {
  id: number;
  detail: string;
  created_at: string;
  resolved_at?: string;
  delivery: string;
};
type AlertsData = { policy: Policy; events: Event[]; mail_enabled: boolean };
const path = '/api/v1/system/operations/alerts';
const channels: Record<string, string> = {
  local: '仅后台',
  submitted: '邮件已提交',
  failed: '邮件发送失败',
  disabled: '邮件未配置',
  pending: '处理中',
};
const date = (v?: string) => (v ? dayjs(v).format('YYYY-MM-DD HH:mm:ss') : '—');
export default function Alerts() {
  const { message } = App.useApp();
  const [edit, setEdit] = useState<Policy>();
  const query = useQuery({
    queryKey: ['operations', 'alerts'],
    queryFn: () => api<AlertsData>(path),
    refetchInterval: 15000,
  });
  const save = useMutation({
    mutationFn: (data: Policy) => api(path, { method: 'PUT', data }),
    onSuccess: () => {
      message.success('告警策略已保存');
      setEdit(undefined);
      void query.refetch();
    },
    onError: (e) => message.error(e.message),
  });
  const policy = query.data?.policy;
  const active = query.data?.events.filter((e) => !e.resolved_at).length;
  return (
    <PageContainer
      subTitle="每 15 秒检查，同一异常恢复前只通知一次"
      extra={
        <Button
          type="primary"
          disabled={!policy}
          onClick={() => setEdit(policy)}
        >
          告警设置
        </Button>
      }
    >
      <QueryState label="告警记录" query={query}>
        {policy && (
          <Card title="触发条件">
            <p>
              CPU ≥ {policy.cpu}%、内存 ≥ {policy.memory}% 或根分区 ≥{' '}
              {policy.disk}%，连续 {policy.samples} 次达标。
            </p>
            <p>
              任务重试后仍失败、数据库访问异常、5 分钟内至少 10 次服务端错误或
              10 分钟内至少 3 条消息失败或待确认。
            </p>
            <Tag color={active ? 'red' : 'green'}>未恢复 {active}</Tag>
            {policy.email
              ? query.data?.mail_enabled
                ? `邮件通知至 ${policy.email}`
                : 'SMTP 未配置，邮件暂不可用'
              : '仅后台记录'}
          </Card>
        )}
        <Card
          style={{ marginTop: 16 }}
          title="告警记录 · 最近 200 条"
          extra={<Button onClick={() => void query.refetch()}>刷新</Button>}
        >
          <Table<Event>
            rowKey="id"
            dataSource={query.data?.events}
            scroll={{ x: 810 }}
            columns={[
              {
                title: '状态',
                render: (_, r) =>
                  r.resolved_at ? (
                    <Tag>已恢复</Tag>
                  ) : (
                    <Tag color="red">未恢复</Tag>
                  ),
              },
              { title: '异常', dataIndex: 'detail' },
              { title: '触发时间', dataIndex: 'created_at', render: date },
              { title: '恢复时间', dataIndex: 'resolved_at', render: date },
              {
                title: '通知',
                dataIndex: 'delivery',
                render: (v: string) => channels[v] ?? v,
              },
            ]}
          />
        </Card>
      </QueryState>
      {edit && (
        <Modal
          open
          title="告警设置"
          onCancel={() => setEdit(undefined)}
          footer={null}
        >
          <Form
            layout="vertical"
            initialValues={edit}
            onFinish={(data: Policy) => save.mutate(data)}
          >
            {Object.entries({
              cpu: 'CPU 使用率 (%)',
              memory: '内存使用率 (%)',
              disk: '根分区使用率 (%)',
              samples: '连续采样次数',
            }).map(([name, label]) => (
              <Form.Item
                key={name}
                name={name}
                label={label}
                rules={[{ required: true }]}
              >
                <InputNumber
                  precision={0}
                  min={1}
                  max={name === 'samples' ? 20 : 100}
                />
              </Form.Item>
            ))}
            <Form.Item
              name="email"
              label="接收邮箱"
              extra="留空仅保留后台记录。发送邮件需要配置 SMTP。"
              rules={[{ type: 'email' }]}
            >
              <Input allowClear />
            </Form.Item>
            <Button type="primary" htmlType="submit" loading={save.isPending}>
              保存设置
            </Button>
          </Form>
        </Modal>
      )}
    </PageContainer>
  );
}
