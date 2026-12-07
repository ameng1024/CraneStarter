import { SafetyCertificateOutlined } from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { App, Button, Form, Input, List, Modal, Tag } from 'antd';
import React, { useState } from 'react';
import {
  changePassword,
  getAccountOverview,
  updateProfile,
} from '@/services/crane/account';

const strengthText: Record<string, { text: string; color: string }> = {
  strong: { text: '强', color: 'success' },
  medium: { text: '中', color: 'warning' },
  weak: { text: '弱', color: 'error' },
};

const maskPhone = (phone?: string) => {
  if (phone?.length !== 11) return phone || '';
  return `${phone.slice(0, 3)}****${phone.slice(7)}`;
};

const maskEmail = (email?: string) => {
  if (!email) return '';
  const [name, domain] = email.split('@');
  if (!domain) return email;
  const head = name.slice(0, 1);
  return `${head}${'*'.repeat(Math.max(name.length - 1, 2))}@${domain}`;
};

const SecurityView: React.FC<{ onGoBinding: () => void }> = ({
  onGoBinding,
}) => {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [passwordOpen, setPasswordOpen] = useState(false);
  const [emailOpen, setEmailOpen] = useState(false);
  const [passwordForm] = Form.useForm<{
    oldPassword: string;
    newPassword: string;
    confirmPassword: string;
  }>();
  const [emailForm] = Form.useForm<{ email: string }>();

  const { data, isLoading } = useQuery({
    queryKey: ['account-overview'],
    queryFn: getAccountOverview,
    select: (overview) => overview,
  });
  const security = data?.security;

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['account-overview'] });

  const passwordMutation = useMutation({
    mutationFn: (values: { oldPassword: string; newPassword: string }) =>
      changePassword(values.oldPassword, values.newPassword),
    onSuccess: () => {
      message.success('密码修改成功');
      setPasswordOpen(false);
      passwordForm.resetFields();
      invalidate();
    },
    onError: (error: Error) => message.error(error.message || '修改失败'),
  });

  const emailMutation = useMutation({
    mutationFn: (email: string) => updateProfile({ email }),
    onSuccess: () => {
      message.success('备用邮箱已更新');
      setEmailOpen(false);
      invalidate();
    },
    onError: (error: Error) => message.error(error.message || '更新失败'),
  });

  const strength = strengthText[security?.password_strength || 'weak'];

  const securityData = [
    {
      title: '账户密码',
      description: (
        <>
          当前密码强度：<Tag color={strength.color}>{strength.text}</Tag>
        </>
      ),
      actions: [
        <Button key="Modify" type="link" onClick={() => setPasswordOpen(true)}>
          修改
        </Button>,
      ],
    },
    {
      title: '密保手机',
      description: security?.phone_bound
        ? `已绑定手机：${maskPhone(security.phone)}`
        : '未绑定手机号，绑定后可使用手机号登录',
      actions: [
        <Button key="Modify" type="link" onClick={onGoBinding}>
          {security?.phone_bound ? '修改' : '绑定'}
        </Button>,
      ],
    },
    {
      title: '备用邮箱',
      description: security?.email
        ? `已绑定邮箱：${maskEmail(security.email)}`
        : '未绑定备用邮箱',
      actions: [
        <Button
          key="Modify"
          type="link"
          onClick={() => {
            emailForm.setFieldsValue({ email: data?.profile.email });
            setEmailOpen(true);
          }}
        >
          修改
        </Button>,
      ],
    },
    {
      title: '最近登录',
      description: security?.last_login_at ? (
        <span>
          <SafetyCertificateOutlined style={{ marginRight: 6 }} />
          {security.last_login_at}
          {security.last_login_ip ? ` · IP ${security.last_login_ip}` : ''}
        </span>
      ) : (
        '暂无登录记录'
      ),
      actions: [],
    },
  ];

  return (
    <>
      <List
        loading={isLoading}
        itemLayout="horizontal"
        dataSource={securityData}
        renderItem={(item) => (
          <List.Item actions={item.actions}>
            <List.Item.Meta title={item.title} description={item.description} />
          </List.Item>
        )}
      />

      <Modal
        title="修改密码"
        open={passwordOpen}
        onCancel={() => setPasswordOpen(false)}
        onOk={() => passwordForm.submit()}
        okText="确认修改"
        confirmLoading={passwordMutation.isPending}
        destroyOnHidden
      >
        <Form
          form={passwordForm}
          layout="vertical"
          requiredMark={false}
          onFinish={(values) =>
            passwordMutation.mutate({
              oldPassword: values.oldPassword,
              newPassword: values.newPassword,
            })
          }
        >
          <Form.Item
            name="oldPassword"
            label="原密码"
            rules={[{ required: true, message: '请输入原密码' }]}
          >
            <Input.Password placeholder="请输入当前密码" />
          </Form.Item>
          <Form.Item
            name="newPassword"
            label="新密码"
            rules={[
              { required: true, message: '请输入新密码' },
              { min: 6, message: '密码至少 6 位' },
            ]}
          >
            <Input.Password placeholder="至少 6 位，建议字母+数字+符号" />
          </Form.Item>
          <Form.Item
            name="confirmPassword"
            label="确认新密码"
            dependencies={['newPassword']}
            rules={[
              { required: true, message: '请再次输入新密码' },
              ({ getFieldValue }) => ({
                validator(_, value) {
                  if (!value || getFieldValue('newPassword') === value) {
                    return Promise.resolve();
                  }
                  return Promise.reject(new Error('两次输入的密码不一致'));
                },
              }),
            ]}
          >
            <Input.Password placeholder="请再次输入新密码" />
          </Form.Item>
        </Form>
      </Modal>

      <Modal
        title="修改备用邮箱"
        open={emailOpen}
        onCancel={() => setEmailOpen(false)}
        onOk={() => emailForm.submit()}
        okText="保存"
        confirmLoading={emailMutation.isPending}
        destroyOnHidden
      >
        <Form
          form={emailForm}
          layout="vertical"
          requiredMark={false}
          onFinish={(values) => emailMutation.mutate(values.email)}
        >
          <Form.Item
            name="email"
            label="邮箱"
            rules={[
              { required: true, message: '请输入邮箱' },
              { type: 'email', message: '邮箱格式不正确' },
            ]}
          >
            <Input placeholder="name@example.com" />
          </Form.Item>
        </Form>
      </Modal>
    </>
  );
};

export default SecurityView;
