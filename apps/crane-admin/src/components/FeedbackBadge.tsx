import { useQuery } from '@tanstack/react-query';
import { Badge } from 'antd';
import { api } from '@/services/crane/http';

type Summary = {
  waiting_staff: number;
  active_alerts: number;
  failed_jobs: number;
};
export const workSummary = {
  queryKey: ['operations', 'summary'],
  queryFn: () => api<Summary>('/api/v1/system/operations/summary'),
  staleTime: 10_000,
  refetchInterval: 30_000,
};

export default function FeedbackBadge() {
  const { data, isError } = useQuery(workSummary);
  if (!data || isError || !data.waiting_staff) return null;
  return (
    <Badge
      count={data.waiting_staff}
      title={`待客服回复 ${data.waiting_staff} 条`}
      size="small"
      style={{ marginInlineStart: 6 }}
    />
  );
}
