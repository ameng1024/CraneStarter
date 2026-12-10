import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { App, List, Switch } from 'antd';
import React from 'react';
import {
  getAccountOverview,
  updateNotifications,
} from '@/services/crane/account';
import type { NotificationItem } from '@/services/crane/types';

const descriptions: Record<string, string> = {
  'user-message': '接收站内信的邮件和短信提醒，消息仍保留在收件箱',
  'system-message': '接收公告的邮件和短信提醒，公告仍保留在收件箱',
  'todo-task': '待办任务将以站内信的形式通知',
};

const NotificationView: React.FC = () => {
  const { message } = App.useApp();
  const queryClient = useQueryClient();

  const { data: items = [], isLoading } = useQuery({
    queryKey: ['account-overview'],
    queryFn: getAccountOverview,
    select: (overview) => overview.notifications,
  });

  const { mutate, isPending } = useMutation({
    mutationFn: updateNotifications,
    onMutate: async (next) => {
      await queryClient.cancelQueries({ queryKey: ['account-overview'] });
      const previous = queryClient.getQueryData(['account-overview']);
      queryClient.setQueryData(['account-overview'], (old: any) => {
        if (!old) return old;
        return {
          ...old,
          notifications: old.notifications.map((item: NotificationItem) => {
            const changed = next.find((n) => n.key === item.key);
            return changed ? { ...item, enabled: changed.enabled } : item;
          }),
        };
      });
      return { previous };
    },
    onError: (error: Error, _next, context) => {
      if (context?.previous) {
        queryClient.setQueryData(['account-overview'], context.previous);
      }
      message.error(error.message || '保存失败');
    },
    onSuccess: () => message.success('通知设置已保存'),
    onSettled: () =>
      queryClient.invalidateQueries({ queryKey: ['account-overview'] }),
  });

  const handleToggle = (item: NotificationItem, enabled: boolean) => {
    mutate([{ key: item.key, title: item.title, enabled }]);
  };

  return (
    <List<NotificationItem>
      loading={isLoading}
      rowKey="key"
      itemLayout="horizontal"
      dataSource={items}
      renderItem={(item) => (
        <List.Item
          actions={[
            <Switch
              key={`${item.key}-switch`}
              checked={item.enabled}
              disabled={isPending}
              checkedChildren="开"
              unCheckedChildren="关"
              onChange={(checked) => handleToggle(item, checked)}
            />,
          ]}
        >
          <List.Item.Meta
            title={item.title}
            description={descriptions[item.key] || '将通过站内信通知'}
          />
        </List.Item>
      )}
    />
  );
};

export default NotificationView;
