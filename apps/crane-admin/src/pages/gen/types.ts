export type Trend = 'up' | 'down' | 'flat';

export interface StatItem {
  label: string;
  value: string;
  suffix?: string;
  trend?: Trend;
  hint?: string;
}

export interface TableBlock {
  type: 'table';
  title?: string;
  columns: string[];
  rows: string[][];
}

export type Block =
  | { type: 'markdown'; content: string }
  | { type: 'stats'; title?: string; items: StatItem[] }
  | TableBlock
  | {
      type: 'list';
      title?: string;
      items: { title: string; description?: string; tag?: string }[];
    }
  | {
      type: 'callout';
      tone?: 'info' | 'warning' | 'success';
      title?: string;
      content: string;
    };

export interface UISchema {
  title: string;
  subtitle?: string;
  blocks: Block[];
}

export interface ParsedSchema {
  schema?: UISchema;
  json?: string;
  error?: string;
}

export interface ChatMessage {
  role: string;
  content: string;
}
