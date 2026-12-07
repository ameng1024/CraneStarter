import { MobileOutlined, QqOutlined, WechatOutlined } from '@ant-design/icons';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Alert,
  App,
  Button,
  Form,
  Input,
  List,
  Modal,
  Popconfirm,
  Space,
  Tag,
} from 'antd';
import React, { useState } from 'react';
import {
  bindProvider,
  getAccountOverview,
  sendPhoneCode,
  unbindProvider,
} from '@/services/crane/account';
import type { BindingItem, BindingProvider } from '@/services/crane/types';
import useStyles from '../style.style';

const providerIcon = (provider: BindingProvider, className?: string) => {
  switch (provider) {
    case 'wechat':
      return <WechatOutlined className={className} />;
    case 'phone':
      return <MobileOutlined className={className} />;
    case 'qq':
      return <QqOutlined className={className} />;
    default:
      return null;
  }
};

const BindingView: React.FC = () => {
  const { styles } = useStyles();
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [form] = Form.useForm<{ phone: string; code: string }>();
  const [target, setTarget] = useState<BindingItem | null>(null);
  const [devCode, setDevCode] = useState('');
  const [sending, setSending] = useState(false);
  const [countdown, setCountdown] = useState(0);

  const { data: bindings = [], isLoading } = useQuery({
    queryKey: ['account-overview'],
    queryFn: getAccountOverview,
    select: (overview) => overview.bindings,
  });

  const invalidate = () =>
    queryClient.invalidateQueries({ queryKey: ['account-overview'] });

  const bindMutation = useMutation({
    mutationFn: bindProvider,
    onSuccess: (item) => {
      message.success(`${item.title}成功`);
      setTarget(null);
      invalidate();
    },
    onError: (error: Error) => message.error(error.message || '绑定失败'),
  });

  const unbindMutation = useMutation({
    mutationFn: unbindProvider,
    onSuccess: () => {
      message.success('已解除绑定');
      invalidate();
    },
    onError: (error: Error) => message.error(error.message || '解绑失败'),
  });

  const handleSendCode = async () => {
    const phone = form.getFieldValue('phone');
    if (!/^1\d{10}$/.test(phone || '')) {
      message.warning('请输入 11 位手机号');
      return;
    }
    setSending(true);
    try {
      const result = await sendPhoneCode(phone);
      setDevCode(result.code || '');
      if (result.code) {
        form.setFieldValue('code', result.code);
        message.success('验证码已生成，开发环境已自动填入');
      } else {
        message.success('验证码已发送，请查收短信');
      }
      setCountdown(60);
      const timer = window.setInterval(() => {
        setCountdown((prev) => {
          if (prev <= 1) {
            window.clearInterval(timer);
            return 0;
          }
          return prev - 1;
        });
      }, 1000);
    } catch (error) {
      message.error((error as Error).message || '验证码发送失败');
    } finally {
      setSending(false);
    }
  };

  const handleConfirm = async () => {
    if (!target) return;
    if (target.provider === 'phone') {
      const values = await form.validateFields();
      bindMutation.mutate({
        provider: 'phone',
        phone: values.phone,
        code: values.code,
      });
      return;
    }
    bindMutation.mutate({ provider: target.provider, code: 'dev-authorize' });
  };

  const handleOpen = (item: BindingItem) => {
    form.resetFields();
    setDevCode('');
    setTarget(item);
  };

  return (
    <>
      <List<BindingItem>
        loading={isLoading}
        itemLayout="horizontal"
        dataSource={bindings}
        renderItem={(item) => (
          <List.Item
            actions={[
              item.bound ? (
                <Popconfirm
                  key="unbind"
                  title={`确认解除${item.title.replace('绑定', '')}绑定？`}
                  description="解绑后将无法使用该方式登录"
                  okText="解绑"
                  cancelText="取消"
                  onConfirm={() => unbindMutation.mutate(item.provider)}
                >
                  <Button type="link" danger loading={unbindMutation.isPending}>
                    解绑
                  </Button>
                </Popconfirm>
              ) : (
                <Button key="bind" type="link" onClick={() => handleOpen(item)}>
                  绑定
                </Button>
              ),
            ]}
          >
            <List.Item.Meta
              avatar={
                <span className={styles.bindingAvatar}>
                  {providerIcon(item.provider, styles[item.provider])}
                </span>
              }
              title={
                <Space size="small">
                  {item.title}
                  {item.bound ? (
                    <Tag color="success">已绑定</Tag>
                  ) : (
                    <Tag>未绑定</Tag>
                  )}
                </Space>
              }
              description={
                <span>
                  {item.description}
                  {item.bound && item.bound_at ? (
                    <span style={{ marginLeft: 8, opacity: 0.65 }}>
                      绑定于 {item.bound_at}
                    </span>
                  ) : null}
                </span>
              }
            />
          </List.Item>
        )}
      />

      <Modal
        title={target?.title}
        open={Boolean(target)}
        onCancel={() => setTarget(null)}
        onOk={handleConfirm}
        okText={target?.provider === 'phone' ? '确认绑定' : '模拟授权并绑定'}
        confirmLoading={bindMutation.isPending}
        destroyOnHidden
      >
        {target?.provider === 'phone' ? (
          <Form form={form} layout="vertical" requiredMark={false}>
            <Form.Item
              name="phone"
              label="手机号"
              rules={[
                { required: true, message: '请输入手机号' },
                { pattern: /^1\d{10}$/, message: '手机号格式不正确' },
              ]}
            >
              <Input placeholder="请输入 11 位手机号" maxLength={11} />
            </Form.Item>
            <Form.Item label="验证码" required>
              <Space.Compact style={{ width: '100%' }}>
                <Form.Item
                  name="code"
                  noStyle
                  rules={[{ required: true, message: '请输入验证码' }]}
                >
                  <Input placeholder="6 位验证码" maxLength={6} />
                </Form.Item>
                <Button
                  onClick={handleSendCode}
                  loading={sending}
                  disabled={countdown > 0}
                >
                  {countdown > 0 ? `${countdown}s 后重发` : '获取验证码'}
                </Button>
              </Space.Compact>
            </Form.Item>
            {devCode ? (
              <Alert
                type="info"
                showIcon
                message={`开发环境验证码：${devCode}（生产环境将由短信通道下发）`}
              />
            ) : null}
          </Form>
        ) : (
          <Alert
            type="info"
            showIcon
            message="当前为联调模式"
            description={`本环境还没有配置${
              target?.provider === 'wechat' ? '微信' : 'QQ'
            }开放平台的 AppID，点击「模拟授权并绑定」会按真实接口写入一条绑定记录。接入 OAuth 后，这里改为跳转授权页并把 code 传给同一个接口即可。`}
          />
        )}
      </Modal>
    </>
  );
};

export default BindingView;
