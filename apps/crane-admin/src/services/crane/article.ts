import { api } from './http';

const BASE = '/api/v1/content';

export type ArticleStatus = 'draft' | 'published';

export type Article = {
  id: string;
  title: string;
  category_id: string;
  category_name: string;
  summary: string;
  content: string;
  cover: string;
  status: ArticleStatus;
  author_id: string;
  author_name: string;
  views: number;
  published_at: string;
  created_at: string;
  updated_at: string;
};

export type ArticleListResult = {
  page: number;
  page_size: number;
  total: number;
  published_count: number;
  draft_count: number;
  list: Article[];
};

export type ArticleListParams = {
  page?: number;
  pageSize?: number;
  keyword?: string;
  categoryId?: string;
  status?: ArticleStatus | '';
};

export const listArticles = ({
  page = 1,
  pageSize = 10,
  keyword,
  categoryId,
  status,
}: ArticleListParams) =>
  api<ArticleListResult>(`${BASE}/articles`, {
    method: 'GET',
    params: {
      page,
      page_size: pageSize,
      ...(keyword ? { keyword } : {}),
      ...(categoryId ? { category_id: categoryId } : {}),
      ...(status ? { status } : {}),
    },
  });

export const getArticle = (id: string) =>
  api<Article>(`${BASE}/articles/${id}`);

export type ArticlePayload = {
  title: string;
  category_id: string;
  summary?: string;
  content?: string;
  cover?: string;
  status?: ArticleStatus;
};

export const createArticle = (payload: ArticlePayload) =>
  api<Article>(`${BASE}/articles`, {
    method: 'POST',
    data: payload,
  });

export const updateArticle = (
  id: string,
  payload: Partial<ArticlePayload>,
) =>
  api<Article>(`${BASE}/articles/${id}`, {
    method: 'PUT',
    data: payload,
  });

export const deleteArticle = (id: string) =>
  api<null>(`${BASE}/articles/${id}`, {
    method: 'DELETE',
  });

export type ArticleCategory = {
  id: string;
  name: string;
  description: string;
  sort: number;
  article_count: number;
  created_at: string;
};

export const listCategories = () =>
  api<ArticleCategory[]>(`${BASE}/categories`);

export type CategoryPayload = {
  name: string;
  description?: string;
  sort?: number;
};

export const createCategory = (payload: CategoryPayload) =>
  api<ArticleCategory>(`${BASE}/categories`, {
    method: 'POST',
    data: payload,
  });

export const updateCategory = (id: string, payload: Partial<CategoryPayload>) =>
  api<ArticleCategory>(`${BASE}/categories/${id}`, {
    method: 'PUT',
    data: payload,
  });

export const deleteCategory = (id: string) =>
  api<null>(`${BASE}/categories/${id}`, {
    method: 'DELETE',
  });
