import {
  AndroidOutlined,
  AppleOutlined,
  CheckCircleOutlined,
  HarmonyOSOutlined,
} from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Form,
  Input,
  Row,
  Select,
  Space,
  Spin,
  Switch,
  Tabs,
  Tag,
  Typography,
} from 'antd';
import type { FC } from 'react';
import { useState } from 'react';
import {
  type AppPlatform,
  type AppVersionPolicy,
  type AppVersionPolicyPayload,
  checkAppVersion,
  listAppVersionPolicies,
  updateAppVersionPolicy,
} from '@/services/crane/appVersion';

const { TextArea } = Input;
const { Text } = Typography;

const PLATFORMS: AppPlatform[] = ['ios', 'android', 'harmonyos'];

const PLATFORM_LABEL: Record<AppPlatform, string> = {
  ios: 'iOS',
  android: 'Android',
  harmonyos: '鸿蒙',
};

const PLATFORM_ICON: Record<AppPlatform, React.ReactNode> = {
  ios: <AppleOutlined />,
  android: <AndroidOutlined />,
  harmonyos: <HarmonyOSOutlined />,
};

const POLICY_HINT =
  '最低支持版本是硬门槛：低于它的 App 启动时必须更新；高于或等于它、但低于最新版本时，只提示有新版本。';

const PolicySummary: FC<{ policy?: AppVersionPolicy }> = ({ policy }) => (
  <Card variant="borderless">
    <Space orientation="vertical" size={6} style={{ width: '100%' }}>
      <Space size={8}>
        <span style={{ fontSize: 18 }}>
          {policy ? PLATFORM_ICON[policy.platform] : null}
        </span>
        <Text strong>{policy ? PLATFORM_LABEL[policy.platform] : '--'}</Text>
        {policy ? (
          <Tag color={policy.enabled ? 'green' : 'default'}>
            {policy.enabled ? '强制更新已开启' : '未启用'}
          </Tag>
        ) : null}
      </Space>
      <Text type="secondary">最低支持版本：{policy?.min_version || '--'}</Text>
      <Text type="secondary">最新版本：{policy?.latest_version || '--'}</Text>
    </Space>
  </Card>
);

type PolicyFormProps = {
  platform: AppPlatform;
  policy?: AppVersionPolicy;
  onSubmit: (payload: AppVersionPolicyPayload) => Promise<void>;
};

const PolicyForm: FC<PolicyFormProps> = ({ platform, policy, onSubmit }) => {
  const { message } = App.useApp();
  const [saving, setSaving] = useState(false);

  const handleFinish = async (values: AppVersionPolicyPayload) => {
    try {
      setSaving(true);
      await onSubmit(values);
    } catch (error) {
      message.error(
        error instanceof Error ? error.message : '保存失败，请重试',
      );
    } finally {
      setSaving(false);
    }
  };

  return (
    <Form<AppVersionPolicyPayload>
      name={platform}
      layout="vertical"
      initialValues={{
        min_version: policy?.min_version || '1.0.0',
        latest_version:
          policy?.latest_version || policy?.min_version || '1.0.0',
        download_url: policy?.download_url || '',
        release_note: policy?.release_note || '',
        enabled: policy?.enabled ?? false,
      }}
      onFinish={handleFinish}
      style={{ maxWidth: 720 }}
    >
      <Alert
        type="info"
        showIcon
        title={`${PLATFORM_LABEL[platform]} 版本策略`}
        description={POLICY_HINT}
        style={{ marginBottom: 20 }}
      />

      <Row gutter={16}>
        <Col xs={24} sm={12}>
          <Form.Item
            name="min_version"
            label="最低支持版本"
            extra="低于该版本时，App 启动后必须强制更新"
            rules={[
              { required: true, message: '请填写最低支持版本' },
              { max: 32, message: '版本号不超过 32 个字符' },
            ]}
          >
            <Input placeholder="例如 1.2.0" />
          </Form.Item>
        </Col>
        <Col xs={24} sm={12}>
          <Form.Item
            name="latest_version"
            label="最新版本"
            extra="仅提示更新时使用，留空默认等于最低支持版本"
            rules={[{ max: 32, message: '版本号不超过 32 个字符' }]}
          >
            <Input placeholder="例如 1.3.0" />
          </Form.Item>
        </Col>
      </Row>

      <Form.Item
        name="download_url"
        label="更新下载地址"
        extra="iOS 填 App Store，Android 填应用市场，鸿蒙填 AppGallery 或安装包地址"
        rules={[
          { max: 500, message: '下载地址不超过 500 个字符' },
          {
            pattern: /^$|^https?:\/\/.+/i,
            message: '下载地址需以 http:// 或 https:// 开头',
          },
        ]}
      >
        <Input placeholder="https://apps.apple.com/app/id000000000" />
      </Form.Item>

      <Form.Item
        name="release_note"
        label="更新说明"
        rules={[{ max: 500, message: '更新说明不超过 500 个字符' }]}
      >
        <TextArea
          rows={3}
          maxLength={500}
          showCount
          placeholder="例如：修复已知问题，优化启动速度"
        />
      </Form.Item>

      <Form.Item
        name="enabled"
        label="开启强制更新"
        valuePropName="checked"
        extra="关闭后接口仍返回版本配置，但不会要求客户端更新"
      >
        <Switch checkedChildren="已开启" unCheckedChildren="已关闭" />
      </Form.Item>

      <Space>
        <Button type="primary" htmlType="submit" loading={saving}>
          保存配置
        </Button>
      </Space>
    </Form>
  );
};

const AppVersionPage: FC = () => {
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [activePlatform, setActivePlatform] = useState<AppPlatform>('ios');
  const [checkPlatform, setCheckPlatform] = useState<AppPlatform>('ios');
  const [checkVersion, setCheckVersion] = useState('1.0.0');

  const { data, isLoading } = useQuery({
    queryKey: ['app-version-policies'],
    queryFn: listAppVersionPolicies,
  });
  const policies = data?.list || [];
  const policyFor = (platform: AppPlatform) =>
    policies.find((item) => item.platform === platform);

  const saveMutation = useMutation({
    mutationFn: ({
      platform,
      payload,
    }: {
      platform: AppPlatform;
      payload: AppVersionPolicyPayload;
    }) => updateAppVersionPolicy(platform, payload),
    onSuccess: () => {
      message.success('版本策略已保存');
      queryClient.invalidateQueries({ queryKey: ['app-version-policies'] });
    },
  });

  const checkMutation = useMutation({
    mutationFn: ({
      platform,
      version,
    }: {
      platform: AppPlatform;
      version: string;
    }) => checkAppVersion(platform, version),
    onError: (error: Error) => message.error(error.message || '检查失败'),
  });

  const checkResult = checkMutation.data;

  const renderCheckResult = () => {
    if (!checkResult) {
      return (
        <Text type="secondary">
          填写版本号并检查，验证当前配置会对客户端返回什么结果。
        </Text>
      );
    }
    if (!checkResult.configured) {
      return (
        <Alert
          type="info"
          showIcon
          title="尚未配置该平台版本策略"
          description="客户端会按「无需更新」处理。"
        />
      );
    }
    if (checkResult.force_update) {
      return (
        <Alert
          type="error"
          showIcon
          title={`需要强制更新，最低支持 ${checkResult.min_version}`}
          description={
            <Space orientation="vertical" size={4}>
              <span>
                当前版本 {checkResult.current_version} 低于最低支持版本，
                force_update = true。
              </span>
              {checkResult.download_url ? (
                <span>下载地址：{checkResult.download_url}</span>
              ) : null}
              {checkResult.release_note ? (
                <span>更新说明：{checkResult.release_note}</span>
              ) : null}
            </Space>
          }
        />
      );
    }
    if (checkResult.has_update) {
      return (
        <Alert
          type="warning"
          showIcon
          title={`发现新版本 ${checkResult.latest_version}`}
          description={`当前版本 ${checkResult.current_version} 不低于最低支持版本，不强制更新，has_update = true。`}
        />
      );
    }
    return (
      <Alert
        type="success"
        showIcon
        icon={<CheckCircleOutlined />}
        title="当前已是最新版本"
        description={`当前版本 ${checkResult.current_version}，无需更新。`}
      />
    );
  };

  return (
    <PageContainer subTitle="配置 iOS / Android / 鸿蒙最低支持版本，低于最低版本的 App 必须强制更新">
      <Spin spinning={isLoading}>
        <Row gutter={16}>
          {PLATFORMS.map((platform) => (
            <Col xs={24} md={8} key={platform}>
              <PolicySummary policy={policyFor(platform)} />
            </Col>
          ))}
        </Row>

        <Card variant="borderless" style={{ marginTop: 16 }}>
          <Tabs
            activeKey={activePlatform}
            onChange={(key) => {
              const platform = key as AppPlatform;
              setActivePlatform(platform);
              setCheckPlatform(platform);
            }}
            items={PLATFORMS.map((platform) => ({
              key: platform,
              label: (
                <Space size={6}>
                  {PLATFORM_ICON[platform]}
                  {PLATFORM_LABEL[platform]}
                  {policyFor(platform)?.enabled ? (
                    <Tag color="green">强制更新</Tag>
                  ) : null}
                </Space>
              ),
              children: (
                <PolicyForm
                  key={`${platform}-${policyFor(platform)?.updated_at || 'new'}`}
                  platform={platform}
                  policy={policyFor(platform)}
                  onSubmit={async (payload) => {
                    await saveMutation.mutateAsync({ platform, payload });
                  }}
                />
              ),
            }))}
          />
        </Card>

        <Card
          variant="borderless"
          title="版本校验"
          style={{ marginTop: 16 }}
          extra={<Text type="secondary">模拟 App 启动时请求</Text>}
        >
          <Space wrap>
            <Select
              value={checkPlatform}
              style={{ width: 120 }}
              options={[
                { label: 'iOS', value: 'ios' },
                { label: 'Android', value: 'android' },
                { label: '鸿蒙', value: 'harmonyos' },
              ]}
              onChange={(value) => setCheckPlatform(value)}
            />
            <Input
              value={checkVersion}
              style={{ width: 220 }}
              placeholder="例如 1.2.0"
              onChange={(event) => setCheckVersion(event.target.value)}
            />
            <Button
              type="primary"
              loading={checkMutation.isPending}
              onClick={() =>
                checkMutation.mutate({
                  platform: checkPlatform,
                  version: checkVersion.trim(),
                })
              }
            >
              检查版本
            </Button>
          </Space>
          <div style={{ marginTop: 16 }}>{renderCheckResult()}</div>
        </Card>
      </Spin>
    </PageContainer>
  );
};

export default AppVersionPage;
