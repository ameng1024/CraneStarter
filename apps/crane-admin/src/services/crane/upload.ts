import { api } from './http';

/** 上传图片到对象存储，返回可直接访问的 URL */
export async function uploadImage(
  file: File,
  scope: 'avatar' | 'article' | 'cover' | 'site' | 'media' = 'article',
) {
  const formData = new FormData();
  formData.append('file', file);
  formData.append('scope', scope);

  const data = await api<{ url: string; key: string }>('/api/v1/upload', {
    method: 'POST',
    data: formData,
  });
  return data.url;
}
