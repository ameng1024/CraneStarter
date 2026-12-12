import { LockOutlined, MobileOutlined, UserOutlined } from '@ant-design/icons';
import {
  LoginForm,
  ProFormCaptcha,
  ProFormText,
} from '@ant-design/pro-components';
import {
  FormattedMessage,
  Helmet,
  history,
  SelectLang,
  useIntl,
  useModel,
} from '@umijs/max';
import { Alert, App, Checkbox, Form, Modal, Tabs } from 'antd';
import { createStyles } from 'antd-style';
import React, { startTransition, useState } from 'react';
import { Footer } from '@/components';
import { login } from '@/services/ant-design-pro/api';
import { getToken } from '@/services/crane/http';
import { sendLoginCode } from '@/services/crane/account';
import Settings from '../../../../config/defaultSettings';

/**
 * Validate redirect URL to prevent open redirect attacks.
 * Only allow same-origin relative paths starting with '/'.
 */
const getSafeRedirectUrl = (redirect: string | null): string => {
  if (!redirect?.startsWith('/')) return '/dashboard/business';

  if (redirect.startsWith('//')) return '/dashboard/business';

  try {
    const parsed = new URL(redirect, window.location.origin);
    if (parsed.origin !== window.location.origin) return '/';
    let path = `${parsed.pathname}${parsed.search}${parsed.hash}`;
    // 兼容旧地址把 /admin 带进 redirect 的情况，避免 history.push 再拼一次前缀
    if (path === '/admin') path = '/';
    if (path.startsWith('/admin/')) path = path.slice('/admin'.length);
    if (path.startsWith('/user/login')) return '/dashboard/business';
    // 路由表里没有 "/"，根路径统一落到欢迎页，否则 push 过去会白屏
    if (path === '/' || path === '') return '/dashboard/business';
    return path;
  } catch {
    return '/dashboard/business';
  }
};

const useStyles = createStyles(({ token }) => {
  return {
    lang: {
      width: 42,
      height: 42,
      lineHeight: '42px',
      position: 'fixed',
      right: 16,
      borderRadius: token.borderRadius,
      ':hover': {
        backgroundColor: token.colorBgTextHover,
      },
    },
    legalLink: {
      border: 0,
      padding: 0,
      color: token.colorLink,
      background: 'transparent',
      cursor: 'pointer',
      '&:hover': { textDecoration: 'underline' },
    },
    container: {
      display: 'flex',
      flexDirection: 'column',
      height: '100vh',
      overflow: 'auto',
      backgroundImage:
        "url('https://mdn.alipayobjects.com/yuyan_qk0oxh/afts/img/V-_oS6r-i7wAAAAAAAAAAAAAFl94AQBr')",
      backgroundSize: '100% 100%',
    },
  };
});

const Lang = () => {
  const { styles } = useStyles();

  return (
    <div className={styles.lang} data-lang>
      {SelectLang && <SelectLang />}
    </div>
  );
};

const LoginMessage: React.FC<{
  content: string;
}> = ({ content }) => {
  return (
    <Alert
      style={{
        marginBottom: 24,
      }}
      title={content}
      type="error"
      showIcon
    />
  );
};

const Login: React.FC = () => {
  const [userLoginState, setUserLoginState] = useState<API.LoginResult>({});
  const [type, setType] = useState<string>('account');
  const [agreed, setAgreed] = useState(false);
  const [reading, setReading] = useState<'user-agreement' | 'privacy-policy'>();
  const [busy, setBusy] = useState(false);
  const [form] = Form.useForm();
  const { initialState, setInitialState } = useModel('@@initialState');
  const { styles } = useStyles();
  const { message } = App.useApp();
  const intl = useIntl();

  const terms = intl.formatMessage({
    id: 'pages.login.terms',
    defaultMessage: '用户协议',
  });
  const privacy = intl.formatMessage({
    id: 'pages.login.privacy',
    defaultMessage: '隐私政策',
  });
  const readerTitle = reading === 'user-agreement' ? terms : privacy;
  const fetchUserInfo = async () => {
    const userInfo = await initialState?.fetchUserInfo?.();
    if (userInfo && getToken()) {
      startTransition(() => {
        setInitialState((s) => ({
          ...s,
          currentUser: userInfo,
        }));
      });
      return true;
    }
    return false;
  };

  const handleSubmit = async (values: API.LoginParams) => {
    if (!agreed || busy) return;
    setBusy(true);
    try {
      setUserLoginState({});
      // 登录
      const msg = await login(
        type === 'mobile'
          ? { type, phone: values.phone, captcha: values.captcha }
          : {
              type,
              username: values.username?.trim(),
              password: values.password,
            },
      );
      if (msg.status === 'ok') {
        const defaultLoginSuccessMessage = intl.formatMessage({
          id: 'pages.login.success',
          defaultMessage: '登录成功！',
        });
        if (!(await fetchUserInfo())) {
          message.error(
            intl.formatMessage({
              id: 'pages.login.profileFailed',
              defaultMessage: '未能读取账号信息，请重试',
            }),
          );
          return;
        }
        message.success(defaultLoginSuccessMessage);
        const urlParams = new URL(window.location.href).searchParams;
        const redirectUrl = getSafeRedirectUrl(urlParams.get('redirect'));
        // 用 SPA 跳转而不是整页刷新：currentUser 已写入 initialState，
        // 直接进后台可避免登录页尾斜杠触发一次多余的守卫重定向。
        history.push(redirectUrl);
        return;
      }
      // 如果失败去设置用户错误信息
      setUserLoginState(msg);
    } catch (error) {
      message.error(
        error instanceof Error ? error.message : '登录失败，请重试！',
      );
    } finally {
      setBusy(false);
    }
  };
  const { status, errorMessage } = userLoginState;

  return (
    <div className={styles.container}>
      <Helmet>
        <title>
          {intl.formatMessage({
            id: 'menu.login',
            defaultMessage: '登录页',
          })}
          {Settings.title && ` - ${Settings.title}`}
        </title>
      </Helmet>
      <Lang />
      <div
        style={{
          flex: '1',
          padding: '32px 0',
        }}
      >
        <LoginForm
          form={form}
          submitter={{ submitButtonProps: { disabled: !agreed || busy } }}
          contentStyle={{
            minWidth: 280,
            maxWidth: '75vw',
          }}
          logo={
            <img
              alt="CraneStarter"
              src="/admin/crane-logo.png"
              style={{ height: 44, borderRadius: 10 }}
            />
          }
          title="CraneStarter"
          subTitle="原生多端工程模板 · 后台管理"
          onFinish={async (values) => {
            await handleSubmit(values as API.LoginParams);
          }}
        >
          <Tabs
            activeKey={type}
            onChange={(key) => {
              setType(key);
              setUserLoginState({});
            }}
            centered
            items={[
              {
                key: 'account',
                label: intl.formatMessage({
                  id: 'pages.login.accountLogin.tab',
                  defaultMessage: '账户密码登录',
                }),
              },
              {
                key: 'mobile',
                label: intl.formatMessage({
                  id: 'pages.login.phoneLogin.tab',
                  defaultMessage: '手机号登录',
                }),
              },
            ]}
          />

          <Alert
            style={{ marginBottom: 24 }}
            type="info"
            showIcon
            title="仅系统账号可登录后台"
          />

          {status === 'error' && (
            <LoginMessage
              content={
                errorMessage ||
                (type === 'account' ? '用户名或密码错误' : '验证码错误或已过期')
              }
            />
          )}

          {type === 'account' && (
            <>
              <ProFormText
                name="username"
                fieldProps={{
                  size: 'large',
                  prefix: <UserOutlined />,
                }}
                placeholder={intl.formatMessage({
                  id: 'pages.login.username.placeholder',
                  defaultMessage: '请输入用户名',
                })}
                rules={[
                  {
                    required: true,
                    message: (
                      <FormattedMessage
                        id="pages.login.username.required"
                        defaultMessage="请输入用户名!"
                      />
                    ),
                  },
                ]}
              />
              <ProFormText.Password
                name="password"
                fieldProps={{
                  size: 'large',
                  prefix: <LockOutlined />,
                }}
                placeholder={intl.formatMessage({
                  id: 'pages.login.password.placeholder',
                  defaultMessage: '请输入密码',
                })}
                rules={[
                  {
                    required: true,
                    message: (
                      <FormattedMessage
                        id="pages.login.password.required"
                        defaultMessage="请输入密码！"
                      />
                    ),
                  },
                ]}
              />
            </>
          )}

          {type === 'mobile' && (
            <>
              <ProFormText
                fieldProps={{
                  size: 'large',
                  prefix: <MobileOutlined />,
                }}
                name="phone"
                placeholder={intl.formatMessage({
                  id: 'pages.login.phoneNumber.placeholder',
                  defaultMessage: '手机号',
                })}
                rules={[
                  {
                    required: true,
                    message: (
                      <FormattedMessage
                        id="pages.login.phoneNumber.required"
                        defaultMessage="请输入手机号！"
                      />
                    ),
                  },
                  {
                    pattern: /^1\d{10}$/,
                    message: (
                      <FormattedMessage
                        id="pages.login.phoneNumber.invalid"
                        defaultMessage="手机号格式错误！"
                      />
                    ),
                  },
                ]}
              />
              <ProFormCaptcha
                fieldProps={{
                  size: 'large',
                  prefix: <LockOutlined />,
                }}
                captchaProps={{
                  disabled: !agreed || busy,
                  size: 'large',
                }}
                placeholder={intl.formatMessage({
                  id: 'pages.login.captcha.placeholder',
                  defaultMessage: '请输入验证码',
                })}
                captchaTextRender={(timing, count) => {
                  if (timing) {
                    return `${count} 秒后重发`;
                  }
                  return intl.formatMessage({
                    id: 'pages.login.phoneLogin.getVerificationCode',
                    defaultMessage: '获取验证码',
                  });
                }}
                name="captcha"
                phoneName="phone"
                rules={[
                  {
                    required: true,
                    message: (
                      <FormattedMessage
                        id="pages.login.captcha.required"
                        defaultMessage="请输入验证码！"
                      />
                    ),
                  },
                ]}
                onGetCaptcha={async (phone) => {
                  if (!agreed || busy) return;
                  try {
                    const result = await sendLoginCode(phone);
                    if (result.code) {
                      // 本地联调：后端直接回传验证码，自动填入方便测试
                      form.setFieldValue('captcha', result.code);
                      message.success(
                        `验证码已发送：${result.code}（开发环境自动填充）`,
                      );
                    } else {
                      message.success('验证码已发送，请查收短信');
                    }
                  } catch (error) {
                    message.error(
                      error instanceof Error
                        ? error.message
                        : '验证码发送失败，请稍后重试',
                    );
                  }
                }}
              />
            </>
          )}
          <div style={{ marginBottom: 20, fontSize: 13 }}>
            <Checkbox
              checked={agreed}
              disabled={busy}
              onChange={(event) => setAgreed(event.target.checked)}
            >
              <FormattedMessage
                id="pages.login.agreement"
                defaultMessage="我已阅读并同意"
              />
            </Checkbox>
            <button
              className={styles.legalLink}
              type="button"
              onClick={() => setReading('user-agreement')}
            >
              {terms}
            </button>
            {' · '}
            <button
              className={styles.legalLink}
              type="button"
              onClick={() => setReading('privacy-policy')}
            >
              {privacy}
            </button>
          </div>
        </LoginForm>
        <Modal
          title={readerTitle}
          open={!!reading}
          onCancel={() => setReading(undefined)}
          footer={null}
          destroyOnHidden
          width={760}
        >
          {reading && (
            <iframe
              title={readerTitle}
              src={`/legal/${reading}`}
              style={{ width: '100%', height: '68vh', border: 0 }}
            />
          )}
        </Modal>
      </div>
      <Footer />
    </div>
  );
};

export default Login;
