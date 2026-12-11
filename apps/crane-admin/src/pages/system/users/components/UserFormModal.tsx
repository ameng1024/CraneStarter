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
  role: string;
};

type UserFormModalProps = {
  open: boolean;
  current?: ManagedUser;
  roleDisabled?: boolean;
  roleOptions?: { label: string; value: string }[];
  onCancel: () => void;
  onSubmit: (
    values: CreateUserPayload | Omit<CreateUserPayload, 'password'>,
  ) => Promise<void>;
};

const UserFormModal: FC<UserFormModalProps> = ({
  open,
  current,
  roleDisabled,
  roleOptions,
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
          {
            validator: (_, value?: string) => {
              const name = (value || '').trim();
              // 历史遗留的短用户名（如 admin）允许原样保存，只要不去改它
              if (isEdit && name === current?.username) {
                return Promise.resolve();
              }
              if (name.length < 6 || name.length > 20) {
                return Promise.reject(
                  new Error('用户名长度为 6-20 个字符'),
                );
              }
              if (/\s/.test(name)) {
                return Promise.reject(new Error('用户名不能包含空格'));
              }
              return Promise.resolve();
            },
          },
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
          placeholder="至少 8 位，含字母和数字"
          rules={[
            { required: true, message: '请输入初始密码' },
            {
              validator: (_, value?: string) => {
                if (!value) return Promise.resolve();
                if (value.length < 8) {
                  return Promise.reject(new Error('密码至少 8 位'));
                }
                if (!/[A-Za-z]/.test(value) || !/\d/.test(value)) {
                  return Promise.reject(
                    new Error('密码需同时包含字母和数字'),
                  );
                }
                return Promise.resolve();
              },
            },
          ]}
        />
      )}
      <ProFormSelect
        name="role"
        label="账号角色"
        fieldProps={{ disabled: roleDisabled }}
        options={
          roleOptions?.length
            ? roleOptions
            : [
                { label: '系统管理员', value: 'admin' },
                { label: '普通用户', value: 'user' },
              ]
        }
        rules={[{ required: true, message: '请选择账号角色' }]}
        extra={
          roleDisabled
            ? '不能修改当前登录账号的角色。'
            : '普通用户只能用于业务端；其它角色都能登录后台，权限在「角色权限」里配置。'
        }
      />
    </ModalForm>
  );
};

export default UserFormModal;
