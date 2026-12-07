import {
  DeleteOutlined,
  EyeOutlined,
  LoadingOutlined,
  PlusOutlined,
} from '@ant-design/icons';
import { App, Button, Modal, Upload } from 'antd';
import type { FC } from 'react';
import { useState } from 'react';
import { uploadImage } from '@/services/crane/upload';
import './cover-uploader.css';

type CoverUploadProps = {
  value?: string;
  onChange?: (value: string) => void;
};

const ALLOWED_TYPES = ['image/png', 'image/jpeg', 'image/webp', 'image/gif'];
const MAX_SIZE = 10 * 1024 * 1024;

const CoverUpload: FC<CoverUploadProps> = ({ value, onChange }) => {
  const { message } = App.useApp();
  const [uploading, setUploading] = useState(false);
  const [preview, setPreview] = useState('');

  return (
    <div className="cover-field">
      {value ? (
        <div className="cover-card">
          <img src={value} alt="文章封面" />
          <div className="cover-actions">
            <Button
              type="text"
              size="small"
              aria-label="预览封面"
              icon={<EyeOutlined />}
              onClick={() => setPreview(value)}
            />
            <Button
              type="text"
              size="small"
              danger
              aria-label="删除封面"
              icon={<DeleteOutlined />}
              onClick={() => onChange?.('')}
            />
          </div>
        </div>
      ) : (
        <Upload
          accept="image/png,image/jpeg,image/webp,image/gif"
          showUploadList={false}
          disabled={uploading}
          beforeUpload={(file) => {
            if (!ALLOWED_TYPES.includes(file.type)) {
              message.error('封面仅支持 PNG / JPG / WebP / GIF 格式');
              return Upload.LIST_IGNORE;
            }
            if (file.size > MAX_SIZE) {
              message.error('封面图片不能超过 10MB');
              return Upload.LIST_IGNORE;
            }
            return true;
          }}
          customRequest={async ({ file, onSuccess, onError }) => {
            try {
              setUploading(true);
              const url = await uploadImage(file as File, 'cover');
              onChange?.(url);
              onSuccess?.({ url });
              message.success('封面上传成功');
            } catch (error) {
              message.error(
                error instanceof Error ? error.message : '封面上传失败',
              );
              onError?.(error as Error);
            } finally {
              setUploading(false);
            }
          }}
        >
          <div className={`cover-trigger${uploading ? ' is-uploading' : ''}`}>
            {uploading ? <LoadingOutlined /> : <PlusOutlined />}
            <span>{uploading ? '上传中…' : '上传封面'}</span>
          </div>
        </Upload>
      )}
      <div className="cover-hint">
        建议 16:9 比例，PNG / JPG / WebP / GIF，10MB 以内
      </div>
      <Modal
        open={Boolean(preview)}
        footer={null}
        onCancel={() => setPreview('')}
        width={760}
        destroyOnHidden
        title="封面预览"
      >
        {preview ? (
          <img
            src={preview}
            alt="封面预览"
            style={{ width: '100%', borderRadius: 8 }}
          />
        ) : null}
      </Modal>
    </div>
  );
};

export default CoverUpload;
