import { isAutomatic } from './service';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Checkbox,
  Form,
  Input,
  Modal,
  Popconfirm,
  Space,
  Table,
  Tag,
} from 'antd';
import { useState } from 'react';
import { QueryState } from '@/components/QueryState';
import { api } from '@/services/crane/http';
import { type Template, templatesPath, templatesQuery } from './service';

export default function Templates() {
  const { message } = App.useApp();
  const client = useQueryClient();
  const [edit, setEdit] = useState<Partial<Template>>();
  const query = useQuery(templatesQuery);
  const change = useMutation({
    mutationFn: ({ id, data }: { id?: string; data?: Template }) =>
      api(templatesPath + (id ? `/${id}` : ''), {
        method: data ? (id ? 'PUT' : 'POST') : 'DELETE',
        data,
      }),
    onSuccess: () => {
      setEdit(undefined);
      message.success('模板已更新');
      void client.invalidateQueries({ queryKey: templatesQuery.queryKey });
    },
    onError: (e) => message.error(e.message),
  });
  return (
    <Card
      title="消息模板"
      extra={
        <Button type="primary" onClick={() => setEdit({})}>
          新建模板
        </Button>
      }
    >
      <QueryState label="消息模板" query={query}>
        <Table<Template>
          rowKey="id"
          dataSource={query.data}
          columns={[
            {
              title: '名称',
              render: (_, r) => (
                <>
                  {r.name}{' '}
                  {isAutomatic(r.id) && (
                    <Tag color="blue">
                      {r.id === 'ticket-closed'
                        ? '结单自动发送'
                        : '工单自动发送'}
                    </Tag>
                  )}
                </>
              ),
            },
            { title: '标题', dataIndex: 'title', ellipsis: true },
            {
              title: '默认渠道',
              render: (_, r) => (
                <>
                  <Tag>站内信</Tag>
                  {r.email && <Tag>邮件</Tag>}
                  {r.sms && <Tag>短信</Tag>}
                </>
              ),
            },
            {
              title: '操作',
              render: (_, r) => (
                <Space>
                  <Button size="small" onClick={() => setEdit(r)}>
                    编辑
                  </Button>
                  {!isAutomatic(r.id) && (
                    <Popconfirm
                      title="删除此模板？已发布的消息不受影响。"
                      onConfirm={() => change.mutate({ id: r.id })}
                    >
                      <Button size="small" danger>
                        删除
                      </Button>
                    </Popconfirm>
                  )}
                </Space>
              ),
            },
          ]}
        />
      </QueryState>
      {edit && (
        <Modal
          open
          title={edit.id ? '编辑模板' : '新建模板'}
          onCancel={() => setEdit(undefined)}
          footer={null}
        >
          <Form
            layout="vertical"
            initialValues={edit}
            onFinish={(data) => change.mutate({ id: edit.id, data })}
          >
            <Form.Item
              name="name"
              label="模板名称"
              rules={[{ required: true, whitespace: true }]}
            >
              <Input maxLength={60} />
            </Form.Item>
            <Form.Item
              name="title"
              label="标题"
              rules={[{ required: true, whitespace: true }]}
            >
              <Input maxLength={120} />
            </Form.Item>
            <Form.Item
              name="content"
              label="正文"
              extra={
                edit.id === 'ticket-closed'
                  ? '工单办结后自动通知登录用户，内部备注不会发送。'
                  : edit.id === 'ticket-reply'
                    ? '客服回复后自动通知工单提交人。只填写固定提醒文案，请勿包含用户信息。'
                    : '可使用 {{活动名称}} 等变量，发布前请替换为具体内容。'
              }
              rules={[{ required: true, whitespace: true }]}
            >
              <Input.TextArea rows={5} maxLength={8000} />
            </Form.Item>
            <Space wrap>
              <Form.Item name="email" valuePropName="checked">
                <Checkbox>邮件提醒</Checkbox>
              </Form.Item>
              <Form.Item name="sms" valuePropName="checked">
                <Checkbox>短信提醒</Checkbox>
              </Form.Item>
            </Space>
            <p>外部渠道只提醒用户查看站内信，沿用服务端通知模板。</p>
            <Button htmlType="submit" type="primary" loading={change.isPending}>
              保存模板
            </Button>
          </Form>
        </Modal>
      )}
    </Card>
  );
}
