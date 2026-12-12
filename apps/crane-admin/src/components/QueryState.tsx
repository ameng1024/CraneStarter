import type { UseQueryResult } from '@tanstack/react-query';
import { Alert, Button, Skeleton } from 'antd';
import type { ReactNode } from 'react';

type Props = {
  label: string;
  query: Pick<
    UseQueryResult,
    'data' | 'isPending' | 'isFetching' | 'error' | 'refetch'
  >;
  children?: ReactNode;
};

/** 只有成功返回的空集合才是空状态。刷新失败时保留数据，并明确标注时效。 */
export function QueryState({ label, query, children }: Props) {
  if (query.isPending)
    return children ? <Skeleton active paragraph={{ rows: 2 }} /> : null;
  const cached = query.data !== undefined;
  return (
    <>
      {query.error && (
        <Alert
          type={cached ? 'warning' : 'error'}
          showIcon
          style={{ marginBottom: 12 }}
          title={
            cached ? `${label}刷新失败，当前显示上次结果` : `${label}加载失败`
          }
          description={query.error.message}
          action={
            <Button
              size="small"
              loading={query.isFetching}
              onClick={() => void query.refetch()}
            >
              重试
            </Button>
          }
        />
      )}
      {cached && children}
    </>
  );
}
