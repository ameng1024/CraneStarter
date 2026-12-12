import {
  App,
  Button,
  Col,
  Drawer,
  Form,
  Input,
  InputNumber,
  Radio,
  Row,
  Select,
  Space,
  Switch,
  Tag,
} from 'antd';
import type { FC } from 'react';
import { useState } from 'react';
import type {
  SiteAsset,
  SiteAssetPayload,
  SiteAssetType,
  SiteLinkType,
} from '@/services/crane/site';
import { POSITION_OPTIONS, TYPE_LABEL } from '../constants';
import AssetImageUpload from './AssetImageUpload';

type AssetFormValues = {
  title: string;
  description?: string;
  position: string;
  images: string[];
  link_type: SiteLinkType;
  link?: string;
  sort?: number;
  status: boolean;
};

type AssetDrawerProps = {
  open: boolean;
  asset?: SiteAsset;
  defaultType: SiteAssetType;
  defaultPosition: string;
  onClose: () => void;
  onSubmit: (payload: SiteAssetPayload) => Promise<void>;
};

const AssetDrawer: FC<AssetDrawerProps> = ({
  open,
  asset,
  defaultType,
  defaultPosition,
  onClose,
  onSubmit,
}) => {
  const { message } = App.useApp();
  const [form] = Form.useForm<AssetFormValues>();
  const [saving, setSaving] = useState(false);
  const type = asset?.type || defaultType;
  const initialImages = asset
    ? asset.images?.length > 0
      ? asset.images
      : asset.image
        ? [asset.image]
        : []
    : [];
  const linkType = Form.useWatch('link_type', form);

  const handleFinish = async (values: AssetFormValues) => {
    try {
      setSaving(true);
      await onSubmit({
        position: values.position,
        type,
        title: values.title.trim(),
        description: values.description?.trim(),
        image: values.images[0],
        images: values.images,
        link_type: values.link_type,
        link: values.link_type === 'none' ? '' : values.link?.trim(),
        sort: values.sort ?? 0,
        status: values.status ? 'enabled' : 'disabled',
      });
      return true;
    } catch (error) {
      message.error(
        error instanceof Error ? error.message : '保存失败，请重试',
      );
      return false;
    } finally {
      setSaving(false);
    }
  };

  return (
    <Drawer
      title={
        <Space size={8}>
          <span>{asset ? '编辑素材' : `新建${TYPE_LABEL[type]}`}</span>
          <Tag color={type === 'banner' ? 'blue' : 'purple'}>
            {TYPE_LABEL[type]}
          </Tag>
        </Space>
      }
      open={open}
      size={640}
      onClose={() => !saving && onClose()}
      destroyOnHidden
      mask={{ closable: !saving }}
      closable={!saving}
      footer={
        <Space style={{ display: 'flex', justifyContent: 'flex-end' }}>
          <Button onClick={onClose} disabled={saving}>
            取消
          </Button>
          <Button type="primary" loading={saving} onClick={() => form.submit()}>
            保存
          </Button>
        </Space>
      }
    >
      <Form<AssetFormValues>
        form={form}
        layout="vertical"
        onFinish={handleFinish}
        initialValues={{
          title: asset?.title,
          description: asset?.description,
          position: asset?.position || defaultPosition,
          images: initialImages,
          link_type: asset?.link_type || 'none',
          link: asset?.link,
          sort: asset?.sort ?? 0,
          status: asset ? asset.status === 'enabled' : true,
        }}
      >
        <Form.Item
          name="title"
          label="标题"
          rules={[
            { required: true, message: '请输入素材标题' },
            { max: 100, message: '标题不超过 100 个字符' },
          ]}
        >
          <Input placeholder="例如：双十一活动主视觉" maxLength={100} />
        </Form.Item>

        <Row gutter={16}>
          <Col span={12}>
            <Form.Item
              name="position"
              label="展位"
              rules={[{ required: true, message: '请选择展位' }]}
              extra="决定素材出现在 App 的哪个页面"
            >
              <Select options={POSITION_OPTIONS} placeholder="选择展位" />
            </Form.Item>
          </Col>
          <Col span={12}>
            <Form.Item name="sort" label="排序" extra="数字越小越靠前">
              <InputNumber min={0} max={9999} style={{ width: '100%' }} />
            </Form.Item>
          </Col>
        </Row>

        <Form.Item
          name="images"
          label={type === 'banner' ? 'Banner 轮播图' : 'UG 通栏轮播图'}
          rules={[{ required: true, message: '请至少上传一张图片' }]}
          extra="多张图片按顺序轮播，共用下方跳转配置"
        >
          <AssetImageUpload type={type} />
        </Form.Item>

        <Form.Item
          name="link_type"
          label="点击跳转"
          rules={[{ required: true, message: '请选择跳转类型' }]}
        >
          <Radio.Group
            optionType="button"
            options={[
              { label: '不跳转', value: 'none' },
              { label: '外部链接', value: 'url' },
              { label: 'APP 页面', value: 'app' },
            ]}
          />
        </Form.Item>

        {linkType !== 'none' && (
          <Form.Item
            name="link"
            label={linkType === 'url' ? '链接地址' : 'APP 页面路径'}
            rules={[
              { required: true, message: '请填写跳转地址' },
              linkType === 'url'
                ? {
                    pattern: /^https?:\/\/.+/i,
                    message: '链接需以 http:// 或 https:// 开头',
                  }
                : {},
            ]}
            extra={
              linkType === 'url'
                ? '外部网页地址，例如 https://cranestarter.dev/activity'
                : '支持页面路径或 deep link，例如 /pages/article/index?id=123 或 cranestarter://article/123'
            }
          >
            <Input
              placeholder={
                linkType === 'url'
                  ? 'https://cranestarter.dev/activity'
                  : '/pages/article/index?id=123'
              }
              maxLength={500}
            />
          </Form.Item>
        )}

        <Form.Item name="description" label="备注">
          <Input.TextArea
            rows={2}
            maxLength={255}
            showCount
            placeholder="仅后台可见，方便运营备注"
          />
        </Form.Item>

        <Form.Item
          name="status"
          label="上线状态"
          valuePropName="checked"
          extra="下线后 App 端不会返回该素材"
        >
          <Switch checkedChildren="上线" unCheckedChildren="下线" />
        </Form.Item>
      </Form>
    </Drawer>
  );
};

export default AssetDrawer;
