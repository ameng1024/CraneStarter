import Conversation, { useConversation } from './Conversation';
import { ReloadOutlined, UserOutlined } from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Avatar,
  Button,
  Card,
  Col,
  Image,
  Input,
  Modal,
  Row,
  Select,
  Space,
  Spin,
  Statistic,
  Table,
  type TableColumnsType,
  Tag,
  Typography,
} from 'antd';
import dayjs from 'dayjs';
import type { FC } from 'react';
import { useState } from 'react';
import {
  type Feedback,
  type FeedbackKind,
  type FeedbackSource,
  type FeedbackStatus,
  getFeedback,
  handleFeedback,
  listFeedbacks,
} from '@/services/crane/feedback';
import { resolveAssetUrl } from '@/services/crane/http';

const { Search } = Input;
const { Text } = Typography;

const KIND_OPTIONS: { value: FeedbackKind; label: FeedbackKind }[] = [
  { value: '功能建议', label: '功能建议' },
  { value: '内容纠错', label: '内容纠错' },
  { value: '产品体验', label: '产品体验' },
  { value: '账号问题', label: '账号问题' },
  { value: '其他', label: '其他' },
];

const SOURCE_OPTIONS: { value: FeedbackSource; label: string }[] = [
  { value: 'web', label: 'Web' },
  { value: 'ios', label: 'iOS' },
  { value: 'android', label: 'Android' },
  { value: 'harmonyos', label: '鸿蒙' },
  { value: 'miniapp', label: '微信小程序' },
  { value: 'desktop', label: '桌面端' },
];

const KIND_COLORS: Record<FeedbackKind, string> = {
  功能建议: 'blue',
  内容纠错: 'orange',
  产品体验: 'geekblue',
  账号问题: 'red',
  其他: 'default',
};

const SOURCE_COLORS: Record<FeedbackSource, string> = {
  web: 'blue',
  ios: 'default',
  android: 'green',
  harmonyos: 'purple',
  miniapp: 'cyan',
  desktop: 'geekblue',
};

const queueTag = (row: Feedback) => {
  if (row.status === 'done') return <Tag color="green">已处理</Tag>;
  if (row.waiting_user) return <Tag color="blue">待用户回复</Tag>;
  if (row.waiting_user === undefined) return <Tag color="orange">待处理</Tag>;
  return <Tag color="orange">待客服回复</Tag>;
};

const sourceLabel = (source: FeedbackSource) =>
  SOURCE_OPTIONS.find((item) => item.value === source)?.label || source;

const FeedbackPage: FC = () => {
  const { message } = App.useApp();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(20);
  const [status, setStatus] = useState<
    FeedbackStatus | 'all' | 'staff' | 'user'
  >(() =>
    new URLSearchParams(window.location.search).get('queue') === 'staff'
      ? 'staff'
      : 'pending',
  );
  const [kind, setKind] = useState<FeedbackKind>();
  const [source, setSource] = useState<FeedbackSource>();
  const [keyword, setKeyword] = useState('');
  const [detail, setDetail] = useState<Feedback>();
  const [hasDraft, setHasDraft] = useState(false);
  const [note, setNote] = useState('');

  const queryKey = ['feedbacks', page, pageSize, status, kind, source, keyword];

  const tickets = useQuery({
    refetchInterval: 30_000,
    queryKey,
    queryFn: () =>
      listFeedbacks({
        page,
        pageSize,
        status: status === 'all' ? undefined : status,
        kind,
        source,
        keyword,
      }),
  });

  const detailQuery = useQuery({
    queryKey: ['feedback', detail?.id],
    queryFn: () => {
      if (!detail?.id) throw new Error('反馈 ID 缺失');
      return getFeedback(detail.id);
    },
    enabled: Boolean(detail?.id),
    refetchInterval: detail?.id ? 15000 : false,
  });

  const { data, isLoading } = tickets;
  const { data: detailData, isLoading: detailLoading } = detailQuery;
  const record = detailData || detail;
  const conversation = useConversation(
    detailQuery.isSuccess ? detailData : undefined,
  );
  const awaitingConversation =
    Boolean(record?.user_id) &&
    (!conversation.isSuccess || conversation.isFetching);

  const handleMutation = useMutation({
    mutationFn: ({
      id,
      adminNote,
      lastReplyId,
    }: {
      id: string;
      adminNote: string;
      lastReplyId?: number;
    }) => handleFeedback(id, adminNote, lastReplyId),
    onSuccess: () => {
      message.success('反馈已标记处理');
      if (
        status !== 'all' &&
        status !== 'done' &&
        page > 1 &&
        data?.list.length === 1
      )
        setPage(page - 1);
      setDetail(undefined);
      void queryClient.invalidateQueries({
        queryKey: ['operations', 'summary'],
      });
      queryClient.invalidateQueries({ queryKey: ['feedbacks'] });
      queryClient.invalidateQueries({ queryKey: ['feedback'] });
    },
    onError: (err: Error) => {
      message.error(err.message || '操作失败');
      if (record?.user_id) void conversation.refetch();
      void detailQuery.refetch();
    },
  });

  const resetFilters = () => {
    setStatus('pending');
    setKind(undefined);
    setSource(undefined);
    setKeyword('');
    setPage(1);
  };

  const openDetail = (item: Feedback) => {
    setHasDraft(false);
    setDetail(item);
    setNote(item.admin_note || '');
  };

  const submitHandle = () => {
    if (
      hasDraft ||
      awaitingConversation ||
      !detailQuery.isSuccess ||
      detailQuery.isFetching ||
      handleMutation.isPending ||
      record?.status !== 'pending'
    )
      return;
    handleMutation.mutate({
      id: record.id,
      adminNote: note.trim(),
      lastReplyId: record.user_id
        ? (conversation.data?.at(-1)?.id ?? 0)
        : undefined,
    });
  };

  const columns: TableColumnsType<Feedback> = [
    {
      title: '最近更新',
      dataIndex: 'updated_at',
      width: 165,
      render: (value: string, row) =>
        dayjs(value || row.created_at).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: '类型',
      dataIndex: 'kind',
      width: 105,
      render: (value: FeedbackKind) => (
        <Tag color={KIND_COLORS[value]}>{value}</Tag>
      ),
    },
    {
      title: '内容',
      dataIndex: 'content',
      ellipsis: true,
      render: (value: string, item) => (
        <span
          title={value}
          style={{ cursor: 'pointer' }}
          onClick={() => openDetail(item)}
        >
          {value}
        </span>
      ),
    },
    {
      title: '来源',
      dataIndex: 'source',
      width: 110,
      render: (value: FeedbackSource) => (
        <Tag color={SOURCE_COLORS[value]}>{sourceLabel(value)}</Tag>
      ),
    },
    {
      title: '用户',
      dataIndex: 'user_name',
      width: 155,
      render: (value: string, item) =>
        item.user_id ? (
          <Space size={8}>
            {item.user_avatar ? (
              <Avatar size={26} src={item.user_avatar} />
            ) : (
              <Avatar size={26} icon={<UserOutlined />} />
            )}
            <span>{value}</span>
          </Space>
        ) : (
          <Text type="secondary">游客</Text>
        ),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 125,
      render: (_, item) => queueTag(item),
    },
    {
      title: '操作',
      key: 'action',
      width: 90,
      render: (_, item) => (
        <Button type="link" size="small" onClick={() => openDetail(item)}>
          查看
        </Button>
      ),
    },
  ];

  const pendingCount = data?.pending_count ?? 0;
  const doneCount = data?.done_count ?? 0;

  return (
    <PageContainer subTitle="回复登录用户的工单，游客反馈请通过预留联系方式处理">
      {data && (
        <Row gutter={16}>
          <Col xs={12} sm={data.waiting_staff === undefined ? 8 : 6}>
            <Card variant="borderless">
              <Statistic
                title={
                  data.waiting_staff === undefined ? '待处理' : '待客服回复'
                }
                value={data.waiting_staff ?? pendingCount}
                suffix="条"
                styles={{
                  content: {
                    color:
                      (data.waiting_staff ?? pendingCount) > 0
                        ? '#fa8c16'
                        : undefined,
                  },
                }}
              />
            </Card>
          </Col>
          {data.waiting_staff !== undefined && (
            <Col xs={12} sm={6}>
              <Card variant="borderless">
                <Statistic
                  title="待用户回复"
                  value={pendingCount - data.waiting_staff}
                  suffix="条"
                />
              </Card>
            </Col>
          )}
          <Col xs={12} sm={data.waiting_staff === undefined ? 8 : 6}>
            <Card variant="borderless">
              <Statistic title="已处理" value={doneCount} suffix="条" />
            </Card>
          </Col>
          <Col xs={12} sm={data.waiting_staff === undefined ? 8 : 6}>
            <Card variant="borderless">
              <Statistic
                title="累计反馈"
                value={pendingCount + doneCount}
                suffix="条"
              />
            </Card>
          </Col>
        </Row>
      )}

      <Card
        variant="borderless"
        style={{ marginTop: 16 }}
        styles={{ body: { padding: 16 } }}
      >
        <Space size={12} wrap>
          <Select
            value={status}
            style={{ width: 130 }}
            onChange={(value: FeedbackStatus | 'all' | 'staff' | 'user') => {
              setStatus(value);
              setPage(1);
            }}
            options={[
              { value: 'pending', label: '全部未结单' },
              { value: 'staff', label: '待客服回复' },
              { value: 'user', label: '待用户回复' },
              { value: 'done', label: '已处理' },
              { value: 'all', label: '全部状态' },
            ]}
          />
          <Select
            placeholder="反馈类型"
            allowClear
            value={kind}
            style={{ width: 140 }}
            onChange={(value) => {
              setKind(value);
              setPage(1);
            }}
            options={KIND_OPTIONS}
          />
          <Select
            placeholder="来源端"
            allowClear
            value={source}
            style={{ width: 150 }}
            onChange={(value) => {
              setSource(value);
              setPage(1);
            }}
            options={SOURCE_OPTIONS}
          />
          <Search
            placeholder="搜索反馈内容 / 联系方式"
            allowClear
            style={{ width: 260 }}
            onSearch={(value) => {
              setKeyword(value.trim());
              setPage(1);
            }}
          />
          <Button onClick={resetFilters}>重置</Button>
          <Button
            icon={<ReloadOutlined />}
            onClick={() =>
              queryClient.invalidateQueries({ queryKey: ['feedbacks'] })
            }
          >
            刷新
          </Button>
        </Space>
      </Card>

      <QueryState label="反馈列表" query={tickets}>
        <Card
          variant="borderless"
          title="反馈工单"
          style={{ marginTop: 16 }}
          extra={<Text type="secondary">共 {data?.total ?? 0} 条</Text>}
        >
          <Table<Feedback>
            rowKey="id"
            loading={isLoading}
            dataSource={data?.list || []}
            columns={columns}
            tableLayout="fixed"
            scroll={{ x: 1080 }}
            pagination={{
              current: page,
              pageSize,
              total: data?.total ?? 0,
              showSizeChanger: true,
              showQuickJumper: true,
              showTotal: (count) => `共 ${count} 条反馈`,
              onChange: (nextPage, nextPageSize) => {
                setPage(nextPage);
                setPageSize(nextPageSize);
              },
            }}
          />
        </Card>
      </QueryState>

      <Modal
        open={Boolean(detail)}
        title={record ? `反馈详情 · ${record.kind}` : '反馈详情'}
        width={640}
        onCancel={() => !handleMutation.isPending && setDetail(undefined)}
        footer={
          record ? (
            <Space>
              <Button
                disabled={handleMutation.isPending}
                onClick={() => setDetail(undefined)}
              >
                关闭
              </Button>
              {record.status === 'pending' && (
                <Button
                  type="primary"
                  disabled={
                    hasDraft ||
                    awaitingConversation ||
                    !detailQuery.isSuccess ||
                    detailQuery.isFetching
                  }
                  loading={handleMutation.isPending}
                  onClick={submitHandle}
                >
                  标记已处理
                </Button>
              )}
            </Space>
          ) : null
        }
      >
        <QueryState label="反馈详情" query={detailQuery} />
        {detailLoading || !record ? (
          <div style={{ padding: '48px 0', textAlign: 'center' }}>
            <Spin />
          </div>
        ) : (
          <div style={{ display: 'flex', flexDirection: 'column', gap: 14 }}>
            <Space size={8} wrap>
              <Tag color={KIND_COLORS[record.kind]}>{record.kind}</Tag>
              <Tag color={SOURCE_COLORS[record.source]}>
                {sourceLabel(record.source)}
              </Tag>
              {queueTag(record)}
              <Text type="secondary">
                {dayjs(record.created_at).format('YYYY-MM-DD HH:mm')}
              </Text>
            </Space>

            <Space size={8}>
              {record.user_id ? (
                <>
                  {record.user_avatar ? (
                    <Avatar size={24} src={record.user_avatar} />
                  ) : (
                    <Avatar size={24} icon={<UserOutlined />} />
                  )}
                  <Text>{record.user_name}</Text>
                </>
              ) : (
                <Text type="secondary">游客提交</Text>
              )}
            </Space>

            <div
              style={{
                background: 'rgba(0, 0, 0, 0.04)',
                borderRadius: 8,
                padding: '12px 14px',
                whiteSpace: 'pre-wrap',
                wordBreak: 'break-word',
                lineHeight: 1.8,
              }}
            >
              {record.content}
            </div>

            {record.images?.length > 0 && (
              <div>
                <Text type="secondary">截图</Text>
                <Image.PreviewGroup>
                  <div
                    style={{
                      display: 'flex',
                      flexWrap: 'wrap',
                      gap: 8,
                      marginTop: 8,
                    }}
                  >
                    {record.images.map((url) => (
                      <Image
                        key={url}
                        src={resolveAssetUrl(url)}
                        alt="反馈截图"
                        width={104}
                        height={104}
                        style={{ objectFit: 'cover', borderRadius: 8 }}
                      />
                    ))}
                  </div>
                </Image.PreviewGroup>
              </div>
            )}

            {record.contact && (
              <div>
                <Text type="secondary">联系方式</Text>
                <div>{record.contact}</div>
              </div>
            )}

            {record.user_id && detailQuery.isSuccess && (
              <Conversation
                query={conversation}
                key={record.id}
                record={record}
                disabled={handleMutation.isPending}
                onDraft={setHasDraft}
              />
            )}
            {hasDraft && (
              <Text type="secondary">
                请先发送或清空公开回复，再标记已处理。
              </Text>
            )}
            {record.status === 'done' ? (
              <>
                <div>
                  <Text type="secondary">
                    处理备注
                    {record.handled_at
                      ? `（${dayjs(record.handled_at).format('YYYY-MM-DD HH:mm')}）`
                      : ''}
                  </Text>
                  <div>{record.admin_note || '—'}</div>
                </div>
                <Text type="secondary">
                  处理人：{record.handled_by || '未记录'}
                </Text>
              </>
            ) : (
              <div style={{ paddingBottom: 24 }}>
                <Text type="secondary">
                  内部备注（用户不可见，最多 500 字）
                </Text>
                <Input.TextArea
                  rows={3}
                  maxLength={500}
                  showCount
                  value={note}
                  onChange={(event) => setNote(event.target.value)}
                  placeholder="记录处理结论，便于后续追溯"
                  style={{ marginTop: 6 }}
                />
              </div>
            )}
          </div>
        )}
      </Modal>
    </PageContainer>
  );
};

export default FeedbackPage;
