import type { Block, ParsedSchema, StatItem, Trend, UISchema } from './types';

const isRecord = (value: unknown): value is Record<string, unknown> =>
  typeof value === 'object' && value !== null && !Array.isArray(value);

const toText = (value: unknown): string => {
  if (typeof value === 'string') return value;
  if (typeof value === 'number' || typeof value === 'boolean')
    return String(value);
  return '';
};

const toTrend = (value: unknown): Trend | undefined => {
  if (value === 'up' || value === 'down' || value === 'flat') return value;
  return undefined;
};

const toStats = (raw: unknown): StatItem[] =>
  Array.isArray(raw)
    ? raw
        .filter(isRecord)
        .map((item) => ({
          label: toText(item.label),
          value: toText(item.value),
          suffix: toText(item.suffix) || undefined,
          trend: toTrend(item.trend),
          hint: toText(item.hint) || undefined,
        }))
        .filter((item) => item.label && item.value)
    : [];

const toBlock = (raw: unknown): Block | null => {
  if (!isRecord(raw)) return null;
  const type = toText(raw.type);

  if (type === 'markdown') {
    const content = toText(raw.content);
    return content ? { type: 'markdown', content } : null;
  }

  if (type === 'stats') {
    const items = toStats(raw.items);
    return items.length ? { type: 'stats', title: toText(raw.title) || undefined, items } : null;
  }

  if (type === 'table') {
    const columns = Array.isArray(raw.columns)
      ? raw.columns.map(toText).filter(Boolean)
      : [];
    const rows = Array.isArray(raw.rows)
      ? raw.rows
          .filter(Array.isArray)
          .map((row) => (row as unknown[]).map(toText))
      : [];
    return columns.length ? { type: 'table', title: toText(raw.title) || undefined, columns, rows } : null;
  }

  if (type === 'list') {
    const items = Array.isArray(raw.items)
      ? raw.items
          .filter(isRecord)
          .map((item) => ({
            title: toText(item.title),
            description: toText(item.description) || undefined,
            tag: toText(item.tag) || undefined,
          }))
          .filter((item) => item.title)
      : [];
    return items.length ? { type: 'list', title: toText(raw.title) || undefined, items } : null;
  }

  if (type === 'callout') {
    const content = toText(raw.content);
    const tone = toText(raw.tone);
    return content || toText(raw.title)
      ? {
          type: 'callout',
          tone: tone === 'warning' || tone === 'success' ? tone : 'info',
          title: toText(raw.title) || undefined,
          content,
        }
      : null;
  }

  return null;
};

/** 从模型输出里找最后一个 ```json 代码块，解析并校验成可渲染的 schema */
export const parseSchema = (content: string): ParsedSchema => {
  if (!content.trim()) return { error: '暂无内容' };

  const fences = [...content.matchAll(/```json\s*([\s\S]*?)```/gi)];
  const candidate =
    fences.at(-1)?.[1] ??
    (/^\s*\{[\s\S]*\}\s*$/.test(content) ? content : undefined);

  if (!candidate) {
    return { error: '还没有拿到结构化结果' };
  }

  let raw: unknown;
  try {
    raw = JSON.parse(candidate);
  } catch {
    return { error: 'JSON 未闭合或格式有误' };
  }

  if (!isRecord(raw)) return { error: '返回结果不是对象' };

  const blocks = Array.isArray(raw.blocks)
    ? raw.blocks.map(toBlock).filter((block): block is Block => block !== null)
    : [];

  if (!blocks.length) return { error: '没有可渲染的区块' };

  const schema: UISchema = {
    title: toText(raw.title) || '未命名页面',
    subtitle: toText(raw.subtitle) || undefined,
    blocks,
  };

  return { schema, json: JSON.stringify(schema, null, 2) };
};
