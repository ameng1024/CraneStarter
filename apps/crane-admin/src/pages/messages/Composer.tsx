import { useMutation, useQuery } from '@tanstack/react-query';
import { Alert, App, Checkbox, Form, Input, Modal, Select, Space } from 'antd';
import { useEffect, useState } from 'react';
import { listUsers } from '@/services/crane/user';
import {
  type Audience,
  getChannels,
  type MessageKind,
  publishMessage,
  templatesQuery,
  isAutomatic,
} from './service';

type Values = {
  kind: MessageKind;
  audience: Audience;
  recipients?: { value: string; label: string }[];
  title: string;
  content: string;
  email?: boolean;
  sms?: boolean;
};

export default function Composer({
  onClose,
  onPublished,
}: {
  onClose: () => void;
  onPublished: () => void;
}) {
  const { message, modal } = App.useApp();
  const [form] = Form.useForm<Values>();
  const kind = Form.useWatch('kind', form) ?? 'message';
  const audience = Form.useWatch('audience', form) ?? 'selected';
  const [keyword, setKeyword] = useState('');
  const [search, setSearch] = useState('');
  const [id] = useState(() => crypto.randomUUID());
  useEffect(() => {
    const timeout = window.setTimeout(() => setSearch(keyword.trim()), 250);
    return () => window.clearTimeout(timeout);
  }, [keyword]);

  const templates = useQuery(templatesQuery);
  const channels = useQuery({
    queryKey: ['message-channels'],
    queryFn: getChannels,
  });
  const users = useQuery({
    queryKey: ['message-recipients', search],
    queryFn: () => listUsers({ keyword: search, pageSize: 30 }),
    enabled: audience === 'selected',
  });
  const publish = useMutation({
    mutationFn: (values: Values) =>
      publishMessage({
        id,
        kind: values.kind,
        audience: values.audience,
        title: values.title.trim(),
        content: values.content.trim(),
        user_ids:
          values.audience === 'selected'
            ? (values.recipients?.map(({ value }) => value) ?? [])
            : [],
        channels: { email: Boolean(values.email), sms: Boolean(values.sms) },
      }),
    onSuccess: (result) => {
      message.success(`已向 ${result.recipient_count} 位用户发布站内消息`);
      onPublished();
    },
    onError: (error) => message.error(error.message),
  });

  const submit = (values: Values) => {
    if (/\{\{[^{}]+\}\}/.test(values.title + values.content)) {
      message.warning('请先替换模板中的变量');
      return;
    }
    if (values.audience === 'all') {
      modal.confirm({
        title: '发布全员公告',
        content: '公告将发送给当前所有可用账号。确认发布？',
        okText: '确认发布',
        onOk: () => publish.mutateAsync(values),
      });
    } else {
      publish.mutate(values);
    }
  };

  return (
    <Modal
      open
      title="发布消息"
      okText="发布"
      confirmLoading={publish.isPending}
      closable={!publish.isPending}
      cancelButtonProps={{ disabled: publish.isPending }}
      onCancel={() => {
        if (!publish.isPending) onClose();
      }}
      onOk={() => form.submit()}
    >
      <Form
        form={form}
        layout="vertical"
        initialValues={{ kind: 'message', audience: 'selected' }}
        onFinish={submit}
      >
        <Form.Item label="使用模板（可选）">
          <Select
            placeholder="选择后填入标题、正文和可用渠道"
            loading={templates.isFetching}
            disabled={channels.isPending}
            options={templates.data
              ?.filter((t) => !isAutomatic(t.id))
              .map((t) => ({
                value: t.id,
                label: t.name,
              }))}
            onChange={(id) => {
              const t = templates.data?.find((t) => t.id === id);
              if (t)
                form.setFieldsValue({
                  title: t.title,
                  content: t.content,
                  email: t.email && !!channels.data?.email,
                  sms: t.sms && !!channels.data?.sms,
                });
            }}
          />
        </Form.Item>
        <div className="grid grid-cols-2 gap-3">
          <Form.Item name="kind" label="消息类型">
            <Select
              options={[
                { value: 'message', label: '站内信' },
                { value: 'announcement', label: '公告' },
              ]}
              onChange={(value: MessageKind) => {
                if (value === 'message')
                  form.setFieldValue('audience', 'selected');
              }}
            />
          </Form.Item>
          <Form.Item name="audience" label="发送范围">
            <Select
              options={[
                { value: 'selected', label: '指定用户' },
                { value: 'all', label: '全员', disabled: kind === 'message' },
              ]}
            />
          </Form.Item>
        </div>
        {audience === 'selected' && (
          <Form.Item
            name="recipients"
            label="收件人"
            rules={[{ required: true, message: '请选择至少一位收件人' }]}
          >
            <Select
              mode="multiple"
              labelInValue
              maxCount={100}
              loading={users.isFetching}
              placeholder="搜索用户名、昵称或邮箱"
              showSearch={{ filterOption: false, onSearch: setKeyword }}
              notFoundContent={
                users.isError ? '用户列表读取失败' : '未找到可用用户'
              }
              options={users.data?.list
                .filter((user) => !user.disabled)
                .map((user) => ({
                  value: user.id,
                  label: user.nickname
                    ? `${user.nickname}（${user.username}）`
                    : user.username,
                }))}
            />
          </Form.Item>
        )}
        <Form.Item
          name="title"
          label="标题"
          rules={[{ required: true, whitespace: true, message: '请输入标题' }]}
        >
          <Input maxLength={120} showCount />
        </Form.Item>
        <Form.Item
          name="content"
          label="正文"
          rules={[{ required: true, whitespace: true, message: '请输入正文' }]}
        >
          <Input.TextArea rows={5} maxLength={8000} showCount />
        </Form.Item>
        <Space size="middle" wrap>
          <Checkbox checked disabled>
            站内信
          </Checkbox>
          <Form.Item name="email" valuePropName="checked" noStyle>
            <Checkbox disabled={!channels.data?.email}>邮件提醒</Checkbox>
          </Form.Item>
          <Form.Item name="sms" valuePropName="checked" noStyle>
            <Checkbox disabled={!channels.data?.sms}>短信提醒</Checkbox>
          </Form.Item>
        </Space>
        {channels.isError && (
          <Alert
            className="mt-3"
            type="warning"
            title="暂时无法获取提醒渠道状态"
          />
        )}
        {channels.data && !channels.data.email && !channels.data.sms && (
          <Alert className="mt-3" type="info" title="邮件和短信渠道尚未配置" />
        )}
      </Form>
    </Modal>
  );
}
