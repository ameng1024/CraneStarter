import { ModalForm, ProFormText } from '@ant-design/pro-components';
import { App } from 'antd';
import type { FC } from 'react';
import type { ManagedUser } from '@/services/crane/user';

type ResetPasswordModalProps = {
  open: boolean;
  user?: ManagedUser;
  onCancel: () => void;
  onSubmit: (password: string) => Promise<void>;
};

/**
 * 管理员重置用户密码。
 * 重置成功后该用户所有设备上的登录态会立即失效，需要用新密码重新登录。
 */
const ResetPasswordModal: FC<ResetPasswordModalProps> = ({
  open,
  user,
  onCancel,
  onSubmit,
}) => {
  const { message } = App.useApp();

  return (
    <ModalForm<{ password: string }>
      open={open}
      title={`重置密码 · ${user?.nickname || user?.username || ''}`}
      width={520}
      modalProps={{ destroyOnHidden: true, onCancel }}
      onFinish={async (values) => {
        try {
          await onSubmit(values.password);
          return true;
        } catch (error) {
          message.error(
            error instanceof Error ? error.message : '重置失败，请重试',
          );
          return false;
        }
      }}
    >
      <ProFormText.Password
        name="password"
        label="新密码"
        placeholder="至少 8 位，含字母和数字"
        extra="重置后该用户在所有设备上会被强制退出登录"
        rules={[
          { required: true, message: '请输入新密码' },
          {
            validator: (_, value?: string) => {
              if (!value) return Promise.resolve();
              if (value.length < 8) {
                return Promise.reject(new Error('密码至少 8 位'));
              }
              if (!/[A-Za-z]/.test(value) || !/\d/.test(value)) {
                return Promise.reject(new Error('密码需同时包含字母和数字'));
              }
              return Promise.resolve();
            },
          },
        ]}
      />
    </ModalForm>
  );
};

export default ResetPasswordModal;
