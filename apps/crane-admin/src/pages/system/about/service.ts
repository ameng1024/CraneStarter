import { api } from '@/services/crane/http';

type Usage = {
  used_bytes: number;
  total_bytes: number;
  percent: number;
};

type Point = {
  at: string;
  cpu_percent: number | null;
  memory_percent: number | null;
};

export type SystemOverview = {
  hostname: string;
  os: string;
  arch: string;
  logical_cpus: number;
  uptime_seconds: number | null;
  sample_interval_seconds: number;
  memory: Usage | null;
  disk: Usage | null;
  history: Point[];
};

export const getSystemOverview = (signal: AbortSignal) =>
  api<SystemOverview>('/api/v1/system/overview', { signal });
