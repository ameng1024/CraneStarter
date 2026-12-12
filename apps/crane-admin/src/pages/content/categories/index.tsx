import { QueryState } from '@/components/QueryState';
import { PlusOutlined } from '@ant-design/icons';
import {
  ModalForm,
  PageContainer,
  ProFormDigit,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Space,
  Table,
  type TableColumnsType,
  Tag,
} from 'antd';
import dayjs from 'dayjs';
import type { FC } from 'react';
import { useState } from 'react';
import {
  type ArticleCategory,
  type CategoryPayload,
  createCategory,
  deleteCategory,
  listCategories,
  updateCategory,
} from '@/services/crane/article';

const Categories: FC = () => {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<ArticleCategory>();

  const categoriesQuery = useQuery({
    queryKey: ['article-categories'],
    queryFn: listCategories,
  });

  const { data = [], isLoading } = categoriesQuery;
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['article-categories'] });
    queryClient.invalidateQueries({ queryKey: ['articles'] });
  };

  const deleteMutation = useMutation({
    mutationFn: deleteCategory,
    onSuccess: () => {
      message.success('分类已删除');
      refresh();
    },
    onError: (error: Error) => message.error(error.message || '删除失败'),
  });

  const handleSubmit = async (values: CategoryPayload) => {
    try {
      if (editing) {
        await updateCategory(editing.id, values);
        message.success('分类已更新');
      } else {
        await createCategory(values);
        message.success('分类已创建');
      }
    } catch (error) {
      message.error(error instanceof Error ? error.message : '保存失败');
      return false;
    }
    setModalOpen(false);
    setEditing(undefined);
    refresh();
    return true;
  };

  const confirmDelete = (category: ArticleCategory) => {
    modal.confirm({
      title: '删除分类',
      content: `确定删除「${category.name}」吗？分类下有文章时无法删除。`,
      okText: '删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: () => deleteMutation.mutateAsync(category.id),
    });
  };

  const columns: TableColumnsType<ArticleCategory> = [
    {
      title: '分类名称',
      dataIndex: 'name',
      width: 180,
      render: (name: string) => <Tag color="blue">{name}</Tag>,
    },
    {
      title: '描述',
      dataIndex: 'description',
      render: (value: string) => value || '-',
    },
    {
      title: '文章数',
      dataIndex: 'article_count',
      width: 100,
      render: (count: number) => `${count} 篇`,
    },
    {
      title: '排序',
      dataIndex: 'sort',
      width: 90,
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 170,
      render: (value: string) =>
        value ? dayjs(value).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: '操作',
      key: 'action',
      width: 140,
      render: (_, category) => (
        <Space size={4}>
          <Button
            type="link"
            size="small"
            onClick={() => {
              setEditing(category);
              setModalOpen(true);
            }}
          >
            编辑
          </Button>
          <Button
            type="link"
            size="small"
            danger
            onClick={() => confirmDelete(category)}
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <PageContainer subTitle="文章分类用于组织与筛选内容">
      <Card
        variant="borderless"
        title="分类列表"
        extra={
          <Button
            type="primary"
            icon={<PlusOutlined />}
            onClick={() => {
              setEditing(undefined);
              setModalOpen(true);
            }}
          >
            新建分类
          </Button>
        }
      >
        <QueryState label="文章分类" query={categoriesQuery}>
          <Table<ArticleCategory>
            rowKey="id"
            size="middle"
            loading={isLoading}
            columns={columns}
            dataSource={data}
            pagination={false}
          />
        </QueryState>
      </Card>

      <ModalForm<CategoryPayload>
        key={editing?.id || 'create'}
        open={modalOpen}
        title={editing ? '编辑分类' : '新建分类'}
        width={520}
        initialValues={
          editing
            ? {
                name: editing.name,
                description: editing.description,
                sort: editing.sort,
              }
            : { sort: 0 }
        }
        modalProps={{
          destroyOnHidden: true,
          onCancel: () => {
            setModalOpen(false);
            setEditing(undefined);
          },
        }}
        onFinish={handleSubmit}
      >
        <ProFormText
          name="name"
          label="分类名称"
          placeholder="例如：产品动态"
          rules={[
            { required: true, message: '请输入分类名称' },
            { max: 50, message: '分类名称不超过 50 个字符' },
          ]}
        />
        <ProFormTextArea
          name="description"
          label="分类描述"
          placeholder="可选"
          fieldProps={{ rows: 2, maxLength: 255, showCount: true }}
        />
        <ProFormDigit
          name="sort"
          label="排序"
          min={0}
          max={9999}
          extra="数字越小越靠前"
        />
      </ModalForm>
    </PageContainer>
  );
};

export default Categories;
