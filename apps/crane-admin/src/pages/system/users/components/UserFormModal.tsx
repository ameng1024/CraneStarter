import {
  ModalForm,
  ProFormSelect,
  ProFormText,
} from '@ant-design/pro-components';
import { App } from 'antd';
import type { FC } from 'react';
import type { CreateUserPayload, ManagedUser } from '@/services/crane/user';
import useStyles from '../style.style';

type UserFormValues = {
  username: string;
  email: string;
  password?: string;
  role: 'admin' | 'user';
};

type UserFormModalProps = {
  open: boolean;
  current?: ManagedUser;
  roleDisabled?: boolean;
  onCancel: () => void;
  onSubmit: (
    values: CreateUserPayload | Omit<CreateUserPayload, 'password'>,
  ) => Promise<void>;
};

const UserFormModal: FC<UserFormModalProps> = ({
  open,
  current,
  roleDisabled,
  onCancel,
  onSubmit,
}) => {
  const { styles } = useStyles();
  const { message } = App.useApp();
  const isEdit = Boolean(current);

  return (
    <ModalForm<UserFormValues>
      open={open}
      title={isEdit ? '编辑用户' : '新建用户'}
      className={styles.standardListForm}
      width={560}
      initialValues={
        isEdit
          ? {
              username: current?.username,
              email: current?.email,
              role: current?.role,
            }
          : { role: 'user' }
      }
      modalProps={{
        destroyOnHidden: true,
        onCancel,
      }}
      onFinish={async (values) => {
        try {
          if (isEdit && current) {
            await onSubmit({
              username: values.username,
              email: values.email,
              role: values.role,
            });
          } else {
            await onSubmit({
              username: values.username,
              email: values.email,
              password: values.password || '',
              role: values.role,
            });
          }
          return true;
        } catch (error) {
          message.error(
            error instanceof Error ? error.message : '保存失败，请重试',
          );
          return false;
        }
      }}
    >
      <ProFormText
        name="username"
        label="用户名"
        placeholder="登录用户名，创建后也可修改"
        rules={[
          { required: true, message: '请输入用户名' },
          { min: 3, max: 50, message: '用户名长度为 3-50 个字符' },
        ]}
      />
      <ProFormText
        name="email"
        label="邮箱"
        placeholder="用于登录与通知"
        rules={[
          { required: true, message: '请输入邮箱' },
          { type: 'email', message: '邮箱格式不正确' },
        ]}
      />
      {!isEdit && (
        <ProFormText.Password
          name="password"
          label="初始密码"
          placeholder="至少 6 位"
          rules={[
            { required: true, message: '请输入初始密码' },
            { min: 6, message: '密码至少 6 位' },
          ]}
        />
      )}
      <ProFormSelect
        name="role"
        label="账号角色"
        fieldProps={{ disabled: roleDisabled }}
        options={[
          { label: '系统管理员', value: 'admin' },
          { label: '普通用户', value: 'user' },
        ]}
        rules={[{ required: true, message: '请选择账号角色' }]}
        extra={
          roleDisabled
            ? '不能修改当前登录账号的角色。'
            : '只有系统管理员可以登录后台；普通用户可留给业务端使用。'
        }
      />
    </ModalForm>
  );
};

export default UserFormModal;
