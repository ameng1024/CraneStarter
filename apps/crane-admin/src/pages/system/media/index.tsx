import {
  CopyOutlined,
  DeleteOutlined,
  PictureOutlined,
  ReloadOutlined,
  UploadOutlined,
} from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Col,
  Empty,
  Image,
  Input,
  Pagination,
  Row,
  Segmented,
  Space,
  Statistic,
  Typography,
  Upload,
} from 'antd';
import dayjs from 'dayjs';
import { useState } from 'react';
import { deleteMedia, listMedia, type MediaAsset } from '@/services/crane/media';
import { uploadImage } from '@/services/crane/upload';

const { Text } = Typography;

const formatSize = (bytes: number) => {
  if (!bytes) return '0 B';
  const units = ['B', 'KB', 'MB', 'GB'];
  let value = bytes;
  let index = 0;
  while (value >= 1024 && index < units.length - 1) {
    value /= 1024;
    index += 1;
  }
  return `${value.toFixed(index === 0 ? 0 : 1)} ${units[index]}`;
};

const MediaLibrary = () => {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(24);
  const [kind, setKind] = useState<'image' | 'video' | 'file' | undefined>(
    'image',
  );
  const [keyword, setKeyword] = useState('');
  const [uploading, setUploading] = useState(false);

  const mediaQuery = useQuery({
    queryKey: ['media', page, pageSize, kind, keyword],
    queryFn: () => listMedia({ page, pageSize, kind, keyword: keyword || undefined }),
  });
  const { data, isFetching, refetch } = mediaQuery;

  const refresh = () =>
    queryClient.invalidateQueries({ queryKey: ['media'] });

  const handleUpload = async (file: File) => {
    setUploading(true);
    try {
      await uploadImage(file, 'media');
      message.success('上传成功，已入库');
      setPage(1);
      refresh();
    } catch (err) {
      message.error((err as Error).message || '上传失败');
    } finally {
      setUploading(false);
    }
    return false;
  };

  const handleDelete = (asset: MediaAsset) => {
    modal.confirm({
      title: `从素材库移除「${asset.name}」？`,
      content: '只删除素材库记录，对象存储里的文件不会删除。',
      okText: '移除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: async () => {
        try {
          await deleteMedia(asset.id);
          message.success('已移除');
          if (data?.list.length === 1 && page > 1) setPage(page - 1);
          refresh();
        } catch (err) {
          message.error((err as Error).message || '删除失败');
        }
      },
    });
  };

  const copyUrl = async (url: string) => {
    try {
      await navigator.clipboard.writeText(url);
      message.success('链接已复制');
    } catch {
      message.warning('复制失败，请手动选择链接');
    }
  };

  const stats = data?.stats;
  const list = data?.list ?? [];

  return (
    <PageContainer
      header={{
        title: '媒体素材',
        subTitle: '后台所有上传的图片统一在这里管理与复用',
      }}
      extra={[
        <Button
          key="refresh"
          icon={<ReloadOutlined />}
          loading={isFetching}
          onClick={() => refetch()}
        >
          刷新
        </Button>,
        <Upload
          key="upload"
          accept="image/png,image/jpeg,image/webp,image/gif"
          showUploadList={false}
          beforeUpload={(file) => handleUpload(file)}
        >
          <Button type="primary" icon={<UploadOutlined />} loading={uploading}>
            上传图片
          </Button>
        </Upload>,
      ]}
    >
      {stats && <Row gutter={[16, 16]} style={{ marginBottom: 16 }}>
        <Col xs={12} md={6}>
          <Card variant="borderless">
            <Statistic title="素材总数" value={stats?.total ?? 0} />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card variant="borderless">
            <Statistic title="今日新增" value={stats?.today ?? 0} />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card variant="borderless">
            <Statistic
              title="图片"
              value={stats?.by_kind?.image ?? 0}
              prefix={<PictureOutlined />}
            />
          </Card>
        </Col>
        <Col xs={12} md={6}>
          <Card variant="borderless">
            <Statistic title="占用空间" value={formatSize(stats?.total_size ?? 0)} />
          </Card>
        </Col>
      </Row>}

      <Card variant="borderless" style={{ marginBottom: 16 }}>
        <Space size={12} wrap>
          <Segmented
            value={kind ?? 'all'}
            onChange={(value) => {
              setKind(value === 'all' ? undefined : (value as 'image'));
              setPage(1);
            }}
            options={[
              { label: '图片', value: 'image' },
              { label: '视频', value: 'video' },
              { label: '其他', value: 'file' },
              { label: '全部', value: 'all' },
            ]}
          />
          <Input.Search
            allowClear
            placeholder="文件名或路径关键字"
            style={{ width: 260 }}
            onSearch={(value) => {
              setKeyword(value.trim());
              setPage(1);
            }}
          />
        </Space>
      </Card>

      <QueryState label="素材库" query={mediaQuery}>
        {list.length === 0 ? (
          <Card variant="borderless">
            <Empty description="暂无符合条件的素材" />
          </Card>
        ) : (
          <Row gutter={[16, 16]}>
            {list.map((asset) => (
              <Col key={asset.id} xs={12} sm={8} md={6} xl={4}>
                <Card
                  variant="borderless"
                  styles={{ body: { padding: 10 } }}
                  cover={
                    asset.kind !== 'image' ? (
                      <div style={{ height: 130, display: 'grid', placeItems: 'center' }}>
                        <Text type="secondary">{asset.kind === 'video' ? '视频' : '文件'} · {asset.mime}</Text>
                      </div>
                    ) : <Image
                      alt={asset.name}
                      src={asset.url}
                      height={130}
                      style={{ objectFit: 'cover' }}
                      preview={{ mask: '预览' }}
                    />
                  }
                  actions={[
                    <Button
                      key="copy"
                      type="text"
                      size="small"
                      icon={<CopyOutlined />}
                      onClick={() => copyUrl(asset.url)}
                    >
                      复制
                    </Button>,
                    <Button
                      key="delete"
                      type="text"
                      size="small"
                      danger
                      icon={<DeleteOutlined />}
                      onClick={() => handleDelete(asset)}
                    >
                      移除
                    </Button>,
                  ]}
                >
                  <Space orientation="vertical" size={0} style={{ width: '100%' }}>
                    <Text ellipsis title={asset.name}>
                      {asset.name}
                    </Text>
                    <Text type="secondary" style={{ fontSize: 12 }}>
                      {formatSize(asset.size)} · {dayjs(asset.created_at).format('MM-DD HH:mm')}
                    </Text>
                  </Space>
                </Card>
              </Col>
            ))}
          </Row>
        )}
      </QueryState>

      <div style={{ marginTop: 16, textAlign: 'right' }}>
        {data && <Pagination
          current={page}
          pageSize={pageSize}
          total={data?.total ?? 0}
          showSizeChanger
          pageSizeOptions={[12, 24, 48, 96]}
          showTotal={(count) => `共 ${count} 个素材`}
          onChange={(nextPage, nextPageSize) => {
            setPage(nextPage);
            setPageSize(nextPageSize);
          }}
        />}
      </div>
    </PageContainer>
  );
};

export default MediaLibrary;
