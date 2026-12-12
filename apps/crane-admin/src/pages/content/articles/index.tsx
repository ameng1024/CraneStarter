import { PlusOutlined } from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Col,
  Input,
  Row,
  Select,
  Space,
  Statistic,
  Table,
  type TableColumnsType,
  Tag,
} from 'antd';
import dayjs from 'dayjs';
import type { FC } from 'react';
import { useState } from 'react';
import {
  type Article,
  type ArticlePayload,
  type ArticleStatus,
  createArticle,
  deleteArticle,
  listArticles,
  listCategories,
  updateArticle,
} from '@/services/crane/article';
import ArticleDrawer from './components/ArticleDrawer';
import useStyles from './style.style';

const { Search } = Input;

const statusMeta: Record<ArticleStatus, { color: string; label: string }> = {
  published: { color: 'green', label: '已发布' },
  draft: { color: 'default', label: '草稿' },
};

const Articles: FC = () => {
  const { styles } = useStyles();
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [keyword, setKeyword] = useState('');
  const [categoryId, setCategoryId] = useState<string>();
  const [status, setStatus] = useState<ArticleStatus>();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const [editing, setEditing] = useState<Article>();

  const queryKey = ['articles', page, pageSize, keyword, categoryId, status];

  const articlesQuery = useQuery({
    queryKey,
    queryFn: () =>
      listArticles({ page, pageSize, keyword, categoryId, status }),
  });

  const categoriesQuery = useQuery({
    queryKey: ['article-categories'],
    queryFn: listCategories,
  });

  const { data, isLoading } = articlesQuery;
  const { data: categories = [] } = categoriesQuery;
  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['articles'] });
    queryClient.invalidateQueries({ queryKey: ['article-categories'] });
  };

  const deleteMutation = useMutation({
    mutationFn: deleteArticle,
    onSuccess: () => {
      message.success('文章已删除');
      if (data?.list.length === 1 && page > 1) setPage(page - 1);
      refresh();
    },
    onError: (error: Error) => message.error(error.message || '删除失败'),
  });

  const statusMutation = useMutation({
    mutationFn: ({ id, next }: { id: string; next: ArticleStatus }) =>
      updateArticle(id, { status: next }),
    onSuccess: (_, variables) => {
      message.success(
        variables.next === 'published' ? '文章已发布' : '文章已转为草稿',
      );
      refresh();
    },
    onError: (error: Error) => message.error(error.message || '操作失败'),
  });

  const handleSubmit = async (payload: ArticlePayload) => {
    if (editing) {
      await updateArticle(editing.id, payload);
      message.success('文章已保存');
    } else {
      await createArticle(payload);
      message.success('文章已创建');
    }
    setDrawerOpen(false);
    setEditing(undefined);
    refresh();
  };

  const confirmDelete = (article: Article) => {
    modal.confirm({
      title: '删除文章',
      content: `确定删除「${article.title}」吗？该操作不可恢复。`,
      okText: '删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: () => deleteMutation.mutateAsync(article.id),
    });
  };

  const columns: TableColumnsType<Article> = [
    {
      title: '文章',
      dataIndex: 'title',
      width: '34%',
      render: (_, article) => (
        <div>
          <div className={styles.articleTitle}>{article.title}</div>
          <div className={styles.articleSummary}>
            {article.summary || '暂无摘要'}
          </div>
        </div>
      ),
    },
    {
      title: '分类',
      dataIndex: 'category_name',
      width: 100,
      render: (name: string) => (name ? <Tag>{name}</Tag> : '-'),
    },
    {
      title: '状态',
      dataIndex: 'status',
      width: 90,
      render: (value: ArticleStatus) => (
        <Tag color={statusMeta[value].color}>{statusMeta[value].label}</Tag>
      ),
    },
    {
      title: '发布时间',
      dataIndex: 'published_at',
      width: 165,
      render: (value: string) =>
        value ? dayjs(value).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      width: 165,
      render: (value: string) =>
        value ? dayjs(value).format('YYYY-MM-DD HH:mm') : '-',
    },
    {
      title: '操作',
      key: 'action',
      width: 180,
      render: (_, article) => (
        <Space size={4}>
          <Button
            type="link"
            size="small"
            onClick={() => {
              setEditing(article);
              setDrawerOpen(true);
            }}
          >
            编辑
          </Button>
          <Button
            type="link"
            size="small"
            onClick={() =>
              statusMutation.mutate({
                id: article.id,
                next: article.status === 'published' ? 'draft' : 'published',
              })
            }
          >
            {article.status === 'published' ? '转草稿' : '发布'}
          </Button>
          <Button
            type="link"
            size="small"
            danger
            onClick={() => confirmDelete(article)}
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <PageContainer subTitle="CMS 文章发布与分类管理">
      {data && <Row gutter={16}>
        <Col xs={24} sm={8}>
          <Card variant="borderless">
            <Statistic title="文章总数" value={data?.total ?? 0} suffix="篇" />
          </Card>
        </Col>
        <Col xs={24} sm={8}>
          <Card variant="borderless">
            <Statistic
              title="已发布"
              value={data?.published_count ?? 0}
              suffix="篇"
            />
          </Card>
        </Col>
        <Col xs={24} sm={8}>
          <Card variant="borderless">
            <Statistic
              title="草稿"
              value={data?.draft_count ?? 0}
              suffix="篇"
            />
          </Card>
        </Col>
      </Row>}
      <QueryState label="文章分类" query={categoriesQuery} />

      <Card
        variant="borderless"
        title="文章列表"
        style={{ marginTop: 24 }}
        styles={{ body: { paddingTop: 8 } }}
        extra={
          <Space wrap>
            <Search
              placeholder="搜索标题 / 摘要"
              allowClear
              style={{ width: 220 }}
              onSearch={(value) => {
                setKeyword(value.trim());
                setPage(1);
              }}
            />
            <Select
              placeholder="全部分类"
              allowClear
              style={{ width: 140 }}
              value={categoryId}
              onChange={(value) => {
                setCategoryId(value);
                setPage(1);
              }}
              options={categories.map((category) => ({
                label: category.name,
                value: category.id,
              }))}
            />
            <Select
              placeholder="全部状态"
              allowClear
              style={{ width: 120 }}
              value={status}
              onChange={(value) => {
                setStatus(value);
                setPage(1);
              }}
              options={[
                { label: '已发布', value: 'published' },
                { label: '草稿', value: 'draft' },
              ]}
            />
            <Button
              type="primary"
              icon={<PlusOutlined />}
              onClick={() => {
                setEditing(undefined);
                setDrawerOpen(true);
              }}
            >
              写文章
            </Button>
          </Space>
        }
      >
        <QueryState label="文章列表" query={articlesQuery}>
          <Table<Article>
            rowKey="id"
            size="middle"
            loading={isLoading}
            columns={columns}
            dataSource={data?.list || []}
            pagination={{
              current: page,
              pageSize,
              total: data?.total || 0,
              showSizeChanger: true,
              showTotal: (count) => `共 ${count} 篇文章`,
              onChange: (nextPage, nextPageSize) => {
                setPage(nextPage);
                setPageSize(nextPageSize);
              },
            }}
            scroll={{ x: 960 }}
          />
        </QueryState>
      </Card>

      <ArticleDrawer
        open={drawerOpen}
        article={editing}
        categories={categories}
        onClose={() => {
          setDrawerOpen(false);
          setEditing(undefined);
        }}
        onSubmit={handleSubmit}
      />
    </PageContainer>
  );
};

export default Articles;
