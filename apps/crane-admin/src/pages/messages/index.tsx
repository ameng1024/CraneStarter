import { PlusOutlined, ReloadOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import { useIntl } from '@umijs/max';
import {
  Alert,
  Button,
  Card,
  Modal,
  Space,
  Table,
  type TableColumnsType,
  Tag,
  Typography,
} from 'antd';
import dayjs from 'dayjs';
import { useState } from 'react';
import Composer from './Composer';
import {
  type DeliveryCount,
  listPublications,
  type Message,
  type Publication,
  pageSize,
} from './service';

const kindLabels = { message: '站内信', announcement: '公告' };
const channelLabels = { email: '邮件', sms: '短信' };
const deliveryLabels: Record<DeliveryCount['status'], string> = {
  pending: '待发送',
  sending: '发送中',
  submitted: '已提交',
  skipped: '已跳过',
  failed: '发送失败',
  unknown: '待确认',
};
const formatDate = (value: string) => dayjs(value).format('YYYY-MM-DD HH:mm');

function DeliverySummary({ counts }: { counts: DeliveryCount[] }) {
  if (!counts.length)
    return <Typography.Text type="secondary">仅站内信</Typography.Text>;
  return (
    <Space size={[0, 6]} wrap>
      {counts.map(({ channel, status, count }) => (
        <Tag
          key={`${channel}-${status}`}
          color={
            status === 'failed' || status === 'unknown' ? 'error' : undefined
          }
        >
          {channelLabels[channel]} {deliveryLabels[status]} {count}
        </Tag>
      ))}
    </Space>
  );
}

export default function MessageCenter() {
  const { formatMessage } = useIntl();
  const client = useQueryClient();
  const [publishedPage, setPublishedPage] = useState(1);
  const [detail, setDetail] = useState<Publication>();
  const [composing, setComposing] = useState(false);

  const published = useQuery({
    queryKey: ['message-publications', publishedPage],
    queryFn: () => listPublications(publishedPage),
    refetchInterval: ({ state }) =>
      state.data?.items.some((item) =>
        item.deliveries.some(
          ({ status }) => status === 'pending' || status === 'sending',
        ),
      )
        ? 5_000
        : false,
  });
  const commonColumns = [
    { title: '标题', dataIndex: 'title', ellipsis: true },
    {
      title: '类型',
      dataIndex: 'kind',
      width: 100,
      render: (kind: Message['kind']) => (
        <Tag color={kind === 'announcement' ? 'blue' : undefined}>
          {kindLabels[kind]}
        </Tag>
      ),
    },
    {
      title: '发布时间',
      dataIndex: 'created_at',
      width: 160,
      render: formatDate,
    },
  ];
  const publishedColumns: TableColumnsType<Publication> = [
    ...commonColumns,
    {
      title: '范围',
      dataIndex: 'audience',
      width: 110,
      render: (audience: Message['audience']) =>
        audience === 'all' ? '全员' : '指定用户',
    },
    {
      title: '已读 / 收件人',
      key: 'read_count',
      width: 125,
      render: (_, item) => `${item.read_count} / ${item.recipient_count}`,
    },
    {
      title: '外部提醒',
      dataIndex: 'deliveries',
      width: 220,
      render: (counts: DeliveryCount[]) => <DeliverySummary counts={counts} />,
    },
    {
      title: '操作',
      key: 'action',
      width: 75,
      render: (_, item) => (
        <Button type="link" size="small" onClick={() => setDetail(item)}>
          查看
        </Button>
      ),
    },
  ];

  return (
    <PageContainer
      title={formatMessage({ id: 'menu.messages', defaultMessage: '消息中心' })}
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined aria-hidden />}
          loading={published.isFetching}
          onClick={() => void published.refetch()}
        >
          刷新
        </Button>,
        <Button
          key="publish"
          type="primary"
          icon={<PlusOutlined aria-hidden />}
          onClick={() => setComposing(true)}
        >
          发布消息
        </Button>,
      ]}
    >
      <Card title="发布记录">
        {published.isError && (
          <Alert
            className="mb-4"
            type="error"
            showIcon
            title={published.error.message}
          />
        )}
        <Table<Publication>
          rowKey="id"
          columns={publishedColumns}
          dataSource={published.data?.items}
          loading={published.isLoading}
          scroll={{ x: 950 }}
          pagination={{
            current: publishedPage,
            pageSize,
            total: published.data?.total,
            showSizeChanger: false,
            onChange: setPublishedPage,
          }}
        />
      </Card>
      {composing && (
        <Composer
          onClose={() => setComposing(false)}
          onPublished={() => {
            setComposing(false);
            setPublishedPage(1);
            void client.invalidateQueries({
              queryKey: ['message-publications'],
            });
          }}
        />
      )}
      {detail && (
        <Modal
          open
          title={detail.title}
          onCancel={() => setDetail(undefined)}
          footer={null}
        >
          <Space wrap>
            <Tag>{kindLabels[detail.kind]}</Tag>
            <Typography.Text type="secondary">
              {formatDate(detail.created_at)}
            </Typography.Text>
          </Space>
          <div className="mt-4 max-h-96 overflow-y-auto whitespace-pre-wrap break-words">
            {detail.content}
          </div>
        </Modal>
      )}
    </PageContainer>
  );
}
