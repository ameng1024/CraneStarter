import {
  ProForm,
  ProFormRadio,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { App, Drawer, Form } from 'antd';
import type { FC } from 'react';
import type {
  Article,
  ArticleCategory,
  ArticlePayload,
  ArticleStatus,
} from '@/services/crane/article';
import CoverUpload from './CoverUpload';
import RichTextEditor from './RichTextEditor';

type ArticleFormValues = {
  title: string;
  category_id: string;
  status: ArticleStatus;
  summary?: string;
  cover?: string;
  content?: string;
};

type ArticleDrawerProps = {
  open: boolean;
  article?: Article;
  categories: ArticleCategory[];
  onClose: () => void;
  onSubmit: (payload: ArticlePayload) => Promise<void>;
};

const ArticleDrawer: FC<ArticleDrawerProps> = ({
  open,
  article,
  categories,
  onClose,
  onSubmit,
}) => {
  const { message } = App.useApp();

  return (
    <Drawer
      title={article ? '编辑文章' : '写文章'}
      open={open}
      size={880}
      onClose={onClose}
      destroyOnHidden
      styles={{ body: { paddingTop: 16 } }}
    >
      <ProForm<ArticleFormValues>
        key={article?.id || 'create'}
        initialValues={
          article
            ? {
                title: article.title,
                category_id: article.category_id,
                status: article.status,
                summary: article.summary,
                cover: article.cover,
                content: article.content,
              }
            : { status: 'draft' }
        }
        onFinish={async (values) => {
          try {
            await onSubmit({
              title: values.title,
              category_id: values.category_id,
              status: values.status,
              summary: values.summary,
              cover: values.cover,
              content: values.content,
            });
            return true;
          } catch (error) {
            message.error(
              error instanceof Error ? error.message : '保存失败，请重试',
            );
            return false;
          }
        }}
        submitter={{
          searchConfig: { submitText: '保存' },
          resetButtonProps: false,
        }}
      >
        <ProFormText
          name="title"
          label="标题"
          placeholder="请输入文章标题"
          rules={[
            { required: true, message: '请输入文章标题' },
            { max: 200, message: '标题不超过 200 个字符' },
          ]}
        />
        <ProFormSelect
          name="category_id"
          label="分类"
          placeholder="请选择文章分类"
          options={categories.map((category) => ({
            label: category.name,
            value: category.id,
          }))}
          rules={[{ required: true, message: '请选择文章分类' }]}
          extra="没有合适的分类？去「分类管理」里先建一个。"
        />
        <ProFormRadio.Group
          name="status"
          label="状态"
          radioType="button"
          options={[
            { label: '草稿', value: 'draft' },
            { label: '发布', value: 'published' },
          ]}
          rules={[{ required: true, message: '请选择文章状态' }]}
        />
        <Form.Item name="cover" label="封面图">
          <CoverUpload />
        </Form.Item>
        <ProFormTextArea
          name="summary"
          label="摘要"
          placeholder="会显示在文章列表与分享卡片中"
          fieldProps={{ rows: 3, maxLength: 500, showCount: true }}
        />
        <Form.Item
          name="content"
          label="正文"
          required
          rules={[
            {
              validator: (_, content?: string) => {
                const text = String(content || '')
                  .replace(/<[^>]*>/g, '')
                  .replace(/&nbsp;/g, ' ')
                  .trim();
                const hasMedia = /<(img|video|iframe)/i.test(content || '');
                if (!text && !hasMedia) {
                  return Promise.reject(new Error('请输入文章正文'));
                }
                return Promise.resolve();
              },
            },
          ]}
        >
          <RichTextEditor />
        </Form.Item>
      </ProForm>
    </Drawer>
  );
};

export default ArticleDrawer;
