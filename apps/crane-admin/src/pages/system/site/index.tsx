import { DeleteOutlined, EditOutlined, PlusOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  Alert,
  App,
  Button,
  Card,
  Col,
  Empty,
  Input,
  Popconfirm,
  Row,
  Select,
  Space,
  Spin,
  Switch,
  Tabs,
  Tag,
} from 'antd';
import type { FC } from 'react';
import { useState } from 'react';
import {
  createSiteAsset,
  deleteSiteAsset,
  listSiteAssets,
  type SiteAsset,
  type SiteAssetPayload,
  type SiteAssetType,
  updateSiteAsset,
} from '@/services/crane/site';
import AssetDrawer from './components/AssetDrawer';
import {
  LINK_TYPE_LABEL,
  POSITION_OPTIONS,
  positionLabel,
  TYPE_LABEL,
} from './constants';
import useStyles from './style.style';

const { Search } = Input;

const Info: FC<{
  title: React.ReactNode;
  value: React.ReactNode;
  bordered?: boolean;
}> = ({ title, value, bordered }) => {
  const { styles } = useStyles();
  return (
    <div className={styles.headerInfo}>
      <span>{title}</span>
      <p>{value}</p>
      {bordered && <em />}
    </div>
  );
};

const SiteManagement: FC = () => {
  const { styles } = useStyles();
  const { message } = App.useApp();
  const queryClient = useQueryClient();

  const [activeType, setActiveType] = useState<SiteAssetType>('banner');
  const [position, setPosition] = useState('activity');
  const [keyword, setKeyword] = useState('');
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<SiteAsset | undefined>();

  const { data, isLoading, isError, error } = useQuery({
    queryKey: ['site-assets', position, keyword],
    queryFn: () => listSiteAssets({ position, keyword }),
  });

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['site-assets'] });
  };

  const toggleMutation = useMutation({
    mutationFn: ({ id, enabled }: { id: string; enabled: boolean }) =>
      updateSiteAsset(id, { status: enabled ? 'enabled' : 'disabled' }),
    onSuccess: (_, variables) => {
      message.success(variables.enabled ? '已上线' : '已下线');
      refresh();
    },
    onError: (err: Error) => message.error(err.message || '操作失败'),
  });

  const removeMutation = useMutation({
    mutationFn: deleteSiteAsset,
    onSuccess: () => {
      message.success('素材已删除');
      refresh();
    },
    onError: (err: Error) => message.error(err.message || '删除失败'),
  });

  const openCreate = () => {
    setEditing(undefined);
    setDrawerOpen(true);
  };

  const openEdit = (asset: SiteAsset) => {
    setEditing(asset);
    setDrawerOpen(true);
  };

  const handleSubmit = async (payload: SiteAssetPayload) => {
    if (editing) {
      await updateSiteAsset(editing.id, payload);
      message.success('素材已更新');
    } else {
      await createSiteAsset(payload);
      message.success('素材已创建');
    }
    setDrawerOpen(false);
    setEditing(undefined);
    refresh();
  };

  const assets = (data?.list || []).filter((item) => item.type === activeType);
  const bannerCount = data?.banner_count ?? 0;
  const ugCount = data?.ug_count ?? 0;
  const onlineCount = (data?.list || []).filter(
    (item) => item.status === 'enabled',
  ).length;

  const extraContent = (
    <Space wrap>
      <Select
        className={styles.positionSelect}
        value={position}
        options={POSITION_OPTIONS}
        onChange={(value) => setPosition(value)}
      />
      <Search
        className={styles.search}
        placeholder="搜索素材标题"
        allowClear
        onSearch={(value) => setKeyword(value.trim())}
      />
      <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
        新建 {TYPE_LABEL[activeType]}
      </Button>
    </Space>
  );

  const renderBanner = (asset: SiteAsset) => {
    const images = asset.images?.length ? asset.images : [asset.image];
    return (
      <div className={styles.bannerCard} key={asset.id}>
        <div className={styles.bannerThumb}>
          <img src={images[0]} alt={asset.title} />
          <Tag
            className={styles.statusTag}
            color={asset.status === 'enabled' ? 'green' : 'default'}
          >
            {asset.status === 'enabled' ? '上线' : '下线'}
          </Tag>
          <span className={styles.sortBadge}>#{asset.sort}</span>
          {images.length > 1 && (
            <span className={styles.carouselBadge}>{images.length} 张轮播</span>
          )}
        </div>
        <div className={styles.bannerBody}>
          <div className={styles.bannerTitle} title={asset.title}>
            {asset.title}
          </div>
          <div className={styles.meta}>
            {images.length} 张图 · {positionLabel(asset.position)} ·{' '}
            {LINK_TYPE_LABEL[asset.link_type]}
          </div>
          <div className={styles.linkText} title={asset.link}>
            {asset.link_type === 'none' ? '无跳转' : asset.link}
          </div>
          <div className={styles.cardFooter}>
            <Switch
              size="small"
              checked={asset.status === 'enabled'}
              loading={
                toggleMutation.isPending &&
                toggleMutation.variables?.id === asset.id
              }
              onChange={(checked) =>
                toggleMutation.mutate({ id: asset.id, enabled: checked })
              }
            />
            <Space size={4}>
              <Button
                type="text"
                size="small"
                icon={<EditOutlined />}
                onClick={() => openEdit(asset)}
              >
                编辑
              </Button>
              <Popconfirm
                title="删除素材"
                description={`确定删除「${asset.title}」吗？`}
                okText="删除"
                cancelText="取消"
                okButtonProps={{ danger: true }}
                onConfirm={() => removeMutation.mutate(asset.id)}
              >
                <Button
                  type="text"
                  size="small"
                  danger
                  icon={<DeleteOutlined />}
                >
                  删除
                </Button>
              </Popconfirm>
            </Space>
          </div>
        </div>
      </div>
    );
  };

  const renderUG = (asset: SiteAsset) => {
    const images = asset.images?.length ? asset.images : [asset.image];
    return (
      <div className={styles.ugCard} key={asset.id}>
        <div className={styles.ugThumb}>
          <img src={images[0]} alt={asset.title} />
          <Tag color={asset.status === 'enabled' ? 'green' : 'default'}>
            {asset.status === 'enabled' ? '上线' : '下线'}
          </Tag>
          {images.length > 1 && (
            <span className={styles.carouselBadge}>{images.length} 张轮播</span>
          )}
        </div>
        <div className={styles.ugBody}>
          <div>
            <div className={styles.ugTitle} title={asset.title}>
              {asset.title}
            </div>
            <div className={styles.meta}>
              {images.length} 张图 · {positionLabel(asset.position)} · 排序{' '}
              {asset.sort}
            </div>
            <div className={styles.linkText} title={asset.link}>
              {asset.link_type === 'none' ? '无跳转' : asset.link}
            </div>
          </div>
          <div className={styles.ugFooter}>
            <Switch
              size="small"
              checked={asset.status === 'enabled'}
              loading={
                toggleMutation.isPending &&
                toggleMutation.variables?.id === asset.id
              }
              onChange={(checked) =>
                toggleMutation.mutate({ id: asset.id, enabled: checked })
              }
            />
            <Space size={0}>
              <Button
                type="text"
                size="small"
                icon={<EditOutlined />}
                aria-label="编辑"
                onClick={() => openEdit(asset)}
              />
              <Popconfirm
                title="删除素材"
                description={`确定删除「${asset.title}」吗？`}
                okText="删除"
                cancelText="取消"
                okButtonProps={{ danger: true }}
                onConfirm={() => removeMutation.mutate(asset.id)}
              >
                <Button
                  type="text"
                  size="small"
                  danger
                  icon={<DeleteOutlined />}
                  aria-label="删除"
                />
              </Popconfirm>
            </Space>
          </div>
        </div>
      </div>
    );
  };

  return (
    <PageContainer subTitle="配置 App 内的 Banner 与 UG 通栏素材，支持跳转外链或 APP 页面">
      <div className={styles.page}>
        <Card variant="borderless">
          <Row>
            <Col sm={8} xs={24}>
              <Info title="Banner 数量" value={`${bannerCount} 张`} bordered />
            </Col>
            <Col sm={8} xs={24}>
              <Info title="UG 数量" value={`${ugCount} 张`} bordered />
            </Col>
            <Col sm={8} xs={24}>
              <Info title="当前展位已上线" value={`${onlineCount} 张`} />
            </Col>
          </Row>
        </Card>

        <Card
          variant="borderless"
          style={{ marginTop: 24 }}
          styles={{ body: { paddingTop: 8 } }}
        >
          <Tabs
            activeKey={activeType}
            onChange={(key) => setActiveType(key as SiteAssetType)}
            tabBarExtraContent={extraContent}
            items={[
              {
                key: 'banner',
                label: `Banner（${bannerCount}）`,
              },
              {
                key: 'ug',
                label: `UG 通栏（${ugCount}）`,
              },
            ]}
          />

          {isError && (
            <Alert
              type="error"
              showIcon
              style={{ marginBottom: 16 }}
              title="素材加载失败"
              description={
                error instanceof Error ? error.message : '请稍后重试'
              }
            />
          )}

          <Spin spinning={isLoading}>
            {assets.length === 0 ? (
              <Empty
                className={styles.empty}
                description={`当前展位还没有 ${TYPE_LABEL[activeType]}`}
              >
                <Button type="primary" onClick={openCreate}>
                  新建{TYPE_LABEL[activeType]}
                </Button>
              </Empty>
            ) : (
              <div
                className={
                  activeType === 'banner' ? styles.bannerGrid : styles.ugGrid
                }
              >
                {assets.map((asset) =>
                  activeType === 'banner'
                    ? renderBanner(asset)
                    : renderUG(asset),
                )}
              </div>
            )}
          </Spin>
        </Card>
      </div>

      <AssetDrawer
        key={editing?.id || `new-${activeType}-${position}`}
        open={drawerOpen}
        asset={editing}
        defaultType={activeType}
        defaultPosition={position}
        onClose={() => {
          setDrawerOpen(false);
          setEditing(undefined);
        }}
        onSubmit={handleSubmit}
      />
    </PageContainer>
  );
};

export default SiteManagement;
