import { UploadOutlined } from '@ant-design/icons';
import type { ProFormInstance } from '@ant-design/pro-components';
import {
  ProForm,
  ProFormDependency,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useModel } from '@umijs/max';
import { App, Avatar, Button, Upload } from 'antd';
import React from 'react';
import {
  avatarUploadUrl,
  getAccountOverview,
  getToken,
  updateProfile,
} from '@/services/crane/account';
import { getCityOptions, provinceOptions } from '@/utils/chinaDivision';
import useStyles from './index.style';

const toSelectValue = (label?: string) => {
  if (!label) return undefined;
  return { label, value: label };
};

const provinceKeyOf = (label?: string) =>
  provinceOptions.find((item) => item.label === label)?.key;

const BaseView: React.FC = () => {
  const { styles } = useStyles();
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const formRef = React.useRef<ProFormInstance>(undefined);

  const { data: profile, isLoading } = useQuery({
    queryKey: ['account-overview'],
    queryFn: getAccountOverview,
    select: (overview) => overview.profile,
  });

  const { mutateAsync: save, isPending } = useMutation({
    mutationFn: updateProfile,
    onSuccess: () => {
      message.success('更新基本信息成功');
      queryClient.invalidateQueries({ queryKey: ['account-overview'] });
    },
  });

  const handleValuesChange = (changedValues: Record<string, unknown>) => {
    if ('province' in changedValues) {
      formRef.current?.setFieldValue('city', undefined);
    }
  };

  const handleFinish = async (values: Record<string, any>) => {
    try {
      await save({
        nickname: values.nickname,
        email: values.email,
        signature: values.profile,
        title: values.title,
        team: values.team,
        province: values.province?.value,
        city: values.city?.value,
        address: values.address,
      });
    } catch (error) {
      message.error((error as Error).message || '保存失败，请重试');
    }
  };

  return (
    <div className={styles.baseView}>
      {isLoading ? null : (
        <>
          <div className={styles.left}>
            <ProForm
              formRef={formRef}
              layout="vertical"
              onFinish={handleFinish}
              onValuesChange={handleValuesChange}
              submitter={{
                searchConfig: { submitText: '更新基本信息' },
                submitButtonProps: { loading: isPending },
              }}
              initialValues={{
                nickname: profile?.nickname,
                email: profile?.email,
                profile: profile?.signature,
                title: profile?.title,
                team: profile?.team,
                country: 'China',
                province: toSelectValue(profile?.province),
                city: toSelectValue(profile?.city),
                address: profile?.address,
              }}
              requiredMark={false}
            >
              <ProFormText
                width="md"
                name="nickname"
                label="昵称"
                placeholder="请输入昵称"
                rules={[{ required: true, message: '请输入您的昵称!' }]}
              />
              <ProFormText
                width="md"
                name="email"
                label="邮箱"
                placeholder="请输入邮箱"
                rules={[
                  { required: true, message: '请输入您的邮箱!' },
                  { type: 'email', message: '邮箱格式不正确' },
                ]}
              />
              <ProFormTextArea
                name="profile"
                label="个人简介"
                placeholder="一句话介绍自己"
                rules={[{ required: true, message: '请输入个人简介!' }]}
              />
              <ProForm.Group size={8}>
                <ProFormText
                  width="sm"
                  name="title"
                  label="职位"
                  placeholder="如：全栈开发"
                />
                <ProFormText
                  width="sm"
                  name="team"
                  label="团队"
                  placeholder="如：CraneStarter"
                />
              </ProForm.Group>
              <ProFormSelect
                width="sm"
                name="country"
                label="国家/地区"
                disabled
                options={[{ label: '中国', value: 'China' }]}
              />
              <ProForm.Group size={8}>
                <ProFormSelect
                  label="所在省份"
                  rules={[{ required: true, message: '请选择所在省份!' }]}
                  width="sm"
                  fieldProps={{ labelInValue: true, showSearch: true }}
                  name="province"
                  options={provinceOptions.map((item) => ({
                    label: item.label,
                    value: item.label,
                  }))}
                />
                <ProFormDependency name={['province']}>
                  {({ province }) => {
                    const provinceKey = provinceKeyOf(province?.value);
                    const cityOptions = provinceKey
                      ? getCityOptions(provinceKey).map((item) => ({
                          label: item.label,
                          value: item.label,
                        }))
                      : [];
                    return (
                      <ProFormSelect
                        label="所在城市"
                        name="city"
                        width="sm"
                        rules={[{ required: true, message: '请选择所在城市!' }]}
                        fieldProps={{ labelInValue: true, showSearch: true }}
                        disabled={!provinceKey}
                        options={cityOptions}
                      />
                    );
                  }}
                </ProFormDependency>
              </ProForm.Group>
              <ProFormText
                width="md"
                name="address"
                label="街道地址"
                placeholder="请输入街道地址"
                rules={[{ required: true, message: '请输入您的街道地址!' }]}
              />
            </ProForm>
          </div>
          <div className={styles.right}>
            <AvatarView
              avatar={profile?.avatar || ''}
              nickname={profile?.nickname}
            />
          </div>
        </>
      )}
    </div>
  );
};
export default BaseView;

const AvatarView: React.FC<{ avatar: string; nickname?: string }> = ({
  avatar,
  nickname,
}) => {
  const { styles } = useStyles();
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const { setInitialState } = useModel('@@initialState');

  return (
    <>
      <div className={styles.avatar_title}>头像</div>
      <div className={styles.avatar}>
        <Avatar
          size={144}
          shape="square"
          src={avatar || undefined}
          style={{ fontSize: 48 }}
        >
          {(nickname || 'U').slice(0, 1)}
        </Avatar>
      </div>
      <Upload
        name="file"
        action={avatarUploadUrl}
        headers={{ Authorization: `Bearer ${getToken()}` }}
        accept="image/png,image/jpeg,image/webp,image/gif"
        showUploadList={false}
        onChange={(info) => {
          if (info.file.status === 'done') {
            const result = info.file.response;
            if (result?.code === 0) {
              message.success('头像已更新');
              const nextAvatar = result.data?.avatar;
              if (nextAvatar) {
                setInitialState((state) => ({
                  ...state,
                  currentUser: state?.currentUser
                    ? { ...state.currentUser, avatar: nextAvatar }
                    : state?.currentUser,
                }));
              }
              queryClient.invalidateQueries({ queryKey: ['account-overview'] });
            } else {
              message.error(result?.message || '头像上传失败');
            }
          } else if (info.file.status === 'error') {
            message.error('头像上传失败，请检查网络或文件大小（≤5MB）');
          }
        }}
      >
        <div className={styles.button_view}>
          <Button icon={<UploadOutlined />}>更换头像</Button>
        </div>
      </Upload>
    </>
  );
};
