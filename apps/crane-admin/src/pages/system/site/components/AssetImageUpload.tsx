import {
  ArrowLeftOutlined,
  ArrowRightOutlined,
  DeleteOutlined,
  EyeOutlined,
  LoadingOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { App, Button, Modal, Upload } from 'antd';
import type { FC } from 'react';
import { useRef, useState } from 'react';
import type { SiteAssetType } from '@/services/crane/site';
import { uploadImage } from '@/services/crane/upload';
import './asset-image-uploader.css';

type AssetImageUploadProps = {
  value?: string[];
  onChange?: (value: string[]) => void;
  type: SiteAssetType;
};

const ALLOWED_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/gif'];
const MAX_SIZE = 10 * 1024 * 1024;
const MAX_IMAGES = 10;

const AssetImageUpload: FC<AssetImageUploadProps> = ({
  value,
  onChange,
  type,
}) => {
  const { message } = App.useApp();
  const images = value || [];
  const imagesRef = useRef(images);
  imagesRef.current = images;
  const [uploading, setUploading] = useState(0);
  const [preview, setPreview] = useState('');

  const isBanner = type === 'banner';
  const sizeStyle = isBanner
    ? { width: 170, height: 96 }
    : { width: 260, height: 65 };
  const hint = isBanner
    ? '建议 16:9（1200×675），可上传多张自动轮播，最多 10 张'
    : '建议 4:1 横向通栏（750×188），可上传多张自动轮播，最多 10 张';

  const update = (next: string[]) => {
    imagesRef.current = next;
    onChange?.(next);
  };

  const append = (url: string) => {
    if (imagesRef.current.includes(url)) return;
    if (imagesRef.current.length >= MAX_IMAGES) {
      message.warning(`最多上传 ${MAX_IMAGES} 张图片`);
      return;
    }
    update([...imagesRef.current, url]);
  };

  const remove = (index: number) => {
    update(imagesRef.current.filter((_, i) => i !== index));
  };

  const move = (index: number, offset: number) => {
    const target = index + offset;
    if (target < 0 || target >= imagesRef.current.length) return;
    const next = [...imagesRef.current];
    [next[index], next[target]] = [next[target], next[index]];
    update(next);
  };

  return (
    <div className="asset-image-uploader">
      <div className="asset-images-list">
        {images.map((url, index) => (
          <div className="asset-image-card" style={sizeStyle} key={url}>
            <img src={url} alt={`轮播图 ${index + 1}`} />
            <span className="asset-image-index">{index + 1}</span>
            <div className="asset-image-actions">
              <Button
                type="text"
                size="small"
                aria-label="前移"
                disabled={index === 0}
                icon={<ArrowLeftOutlined />}
                onClick={() => move(index, -1)}
              />
              <Button
                type="text"
                size="small"
                aria-label="后移"
                disabled={index === images.length - 1}
                icon={<ArrowRightOutlined />}
                onClick={() => move(index, 1)}
              />
              <Button
                type="text"
                size="small"
                aria-label="预览图片"
                icon={<EyeOutlined />}
                onClick={() => setPreview(url)}
              />
              <Button
                type="text"
                size="small"
                danger
                aria-label="删除图片"
                icon={<DeleteOutlined />}
                onClick={() => remove(index)}
              />
            </div>
          </div>
        ))}

        {images.length < MAX_IMAGES && (
          <Upload
            accept="image/png,image/jpeg,image/webp,image/gif"
            multiple
            showUploadList={false}
            disabled={uploading > 0}
            beforeUpload={(file) => {
              if (!ALLOWED_TYPES.includes(file.type)) {
                message.error('仅支持 PNG / JPG / WebP / GIF');
                return Upload.LIST_IGNORE;
              }
              if (file.size > MAX_SIZE) {
                message.error('图片不能超过 10MB');
                return Upload.LIST_IGNORE;
              }
              return true;
            }}
            customRequest={async ({ file, onSuccess, onError }) => {
              try {
                setUploading((count) => count + 1);
                const url = await uploadImage(file as File, 'site');
                append(url);
                onSuccess?.({ url });
              } catch (error) {
                message.error(
                  error instanceof Error ? error.message : '图片上传失败',
                );
                onError?.(error as Error);
              } finally {
                setUploading((count) => count - 1);
              }
            }}
          >
            <div
              className={`asset-image-trigger${uploading > 0 ? ' is-uploading' : ''}`}
              style={sizeStyle}
            >
              {uploading > 0 ? <LoadingOutlined /> : <PlusOutlined />}
              <span>{uploading > 0 ? '上传中…' : '添加图片'}</span>
              <small>
                {images.length}/{MAX_IMAGES}
              </small>
            </div>
          </Upload>
        )}
      </div>
      <div className="asset-image-hint">{hint}</div>
      <Modal
        open={Boolean(preview)}
        footer={null}
        onCancel={() => setPreview('')}
        width={760}
        destroyOnHidden
        title="图片预览"
      >
        {preview ? (
          <img
            src={preview}
            alt="素材预览"
            style={{ width: '100%', borderRadius: 8 }}
          />
        ) : null}
      </Modal>
    </div>
  );
};

export default AssetImageUpload;
