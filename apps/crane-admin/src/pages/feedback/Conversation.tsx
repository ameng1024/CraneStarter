import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { App, Button, Input, Select, Space, Tag } from 'antd';
import dayjs from 'dayjs';
import { useState } from 'react';
import { QueryState } from '@/components/QueryState';
import type { Feedback } from '@/services/crane/feedback';
import { api } from '@/services/crane/http';

type Reply = {
  id: number;
  staff: boolean;
  created_at: string;
  content: string;
};
export function useConversation(record?: Feedback) {
  return useQuery({
    queryKey: ['conversation', record?.id],
    enabled: !!record?.user_id,
    queryFn: () =>
      api<Reply[]>(`/api/v1/system/feedbacks/${record?.id}/replies`),
    refetchInterval: record?.status === 'pending' ? 15000 : false,
  });
}

export default function Conversation({
  query,
  record,
  disabled,
  onDraft,
}: {
  query: ReturnType<typeof useConversation>;
  record: Feedback;
  disabled: boolean;
  onDraft: (hasDraft: boolean) => void;
}) {
  const { message } = App.useApp();
  const [content, setContent] = useState('');
  const client = useQueryClient();
  const path = `/api/v1/system/feedbacks/${record.id}/replies`;
  const update = (v: string) => {
    setContent(v);
    onDraft(!!v.trim());
  };
  const send = useMutation({
    mutationFn: () =>
      api(path, { method: 'POST', data: { content: content.trim() } }),
    onSuccess: () => {
      update('');
      message.success('已回复并发送站内提醒');
      void query.refetch();
      void client.invalidateQueries({ queryKey: ['feedbacks'] });
      void client.invalidateQueries({ queryKey: ['feedback', record.id] });
      void client.invalidateQueries({ queryKey: ['operations', 'summary'] });
    },
    onError: (e) => message.error(e.message),
  });
  return (
    <QueryState label="工单对话" query={query}>
      <strong>工单对话</strong>
      <div className="max-h-72 overflow-y-auto">
        {!query.data?.length && '暂无回复'}
        {query.data?.map((r) => (
          <div key={r.id} className="mb-3">
            <Tag color={r.staff ? 'blue' : undefined}>
              {r.staff ? '客服' : '用户'}
            </Tag>
            {dayjs(r.created_at).format('MM-DD HH:mm')}
            <div className="whitespace-pre-wrap break-words">{r.content}</div>
          </div>
        ))}
      </div>
      {record.status === 'pending' && (
        <Space orientation="vertical" style={{ width: '100%' }}>
          <Select
            value={undefined}
            style={{ width: '100%' }}
            placeholder="插入快捷回复"
            disabled={send.isPending}
            options={[
              '已收到你的反馈，我们正在排查。',
              '请补充出现问题时的操作步骤和应用版本。',
              '问题已修复，请更新后重试。',
            ].map((value) => ({ label: value, value }))}
            onChange={(value: string) =>
              update((content + value).slice(0, 1000))
            }
          />
          <Input.TextArea
            placeholder="公开回复，用户可见"
            rows={3}
            maxLength={1000}
            value={content}
            disabled={send.isPending}
            onChange={(e) => update(e.target.value)}
          />
          <Button
            loading={send.isPending}
            disabled={disabled || !content.trim() || query.isError}
            onClick={() => send.mutate()}
          >
            发送回复
          </Button>
        </Space>
      )}
    </QueryState>
  );
}
