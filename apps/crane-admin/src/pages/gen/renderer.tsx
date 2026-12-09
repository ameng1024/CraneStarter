import {
  ArrowDownOutlined,
  ArrowUpOutlined,
  MinusOutlined,
} from '@ant-design/icons';
import XMarkdown from '@ant-design/x-markdown';
import {
  Alert,
  Card,
  Col,
  Flex,
  List,
  Row,
  Statistic,
  Table,
  Tag,
  theme,
  Typography,
} from 'antd';
import React from 'react';

import { useStyles } from './style';
import type { Block, StatItem, UISchema } from './types';

const TrendIcon: React.FC<{ item: StatItem; color: string }> = ({
  item,
  color,
}) => {
  if (item.trend === 'up') return <ArrowUpOutlined style={{ color }} />;
  if (item.trend === 'down') return <ArrowDownOutlined style={{ color }} />;
  if (item.trend === 'flat') return <MinusOutlined style={{ color }} />;
  return null;
};

const StatsBlock: React.FC<{ block: Extract<Block, { type: 'stats' }> }> = ({
  block,
}) => {
  const { token } = theme.useToken();
  const trendColor = (trend?: StatItem['trend']) =>
    trend === 'up'
      ? token.colorSuccess
      : trend === 'down'
        ? token.colorError
        : token.colorTextTertiary;
  const span = block.items.length >= 3 ? 8 : 12;

  return (
    <div>
      {block.title && (
        <Typography.Text type="secondary">{block.title}</Typography.Text>
      )}
      <Row gutter={[12, 12]} style={{ marginTop: block.title ? 8 : 0 }}>
        {block.items.map((item) => (
          <Col key={`${item.label}-${item.value}`} xs={24} sm={span}>
            <Card size="small" variant="borderless">
              <Statistic
                title={item.label}
                value={item.value}
                suffix={item.suffix}
              />
              {item.hint && (
                <Typography.Text
                  style={{ fontSize: 12, color: trendColor(item.trend) }}
                >
                  <TrendIcon item={item} color={trendColor(item.trend)} />{' '}
                  {item.hint}
                </Typography.Text>
              )}
            </Card>
          </Col>
        ))}
      </Row>
    </div>
  );
};

const TableBlockView: React.FC<{
  block: Extract<Block, { type: 'table' }>;
}> = ({ block }) => {
  // 文本长的列不省略，给固定宽度让它换行，避免内容被截断看不到
  const columns = block.columns.map((title, index) => {
    const longest = block.rows.reduce(
      (max, row) => Math.max(max, (row[index] ?? '').length),
      0,
    );
    const wide = longest > 24;
    return {
      title,
      dataIndex: `col-${index}`,
      key: `col-${index}`,
      ellipsis: !wide,
      width: wide ? 320 : undefined,
    };
  });
  const dataSource = block.rows.map((row, rowIndex) => {
    const record: Record<string, string> = { key: String(rowIndex) };
    block.columns.forEach((_, colIndex) => {
      record[`col-${colIndex}`] = row[colIndex] ?? '';
    });
    return record;
  });

  return (
    <div>
      {block.title && (
        <Typography.Text type="secondary">{block.title}</Typography.Text>
      )}
      <Table
        size="small"
        columns={columns}
        dataSource={dataSource}
        pagination={false}
        scroll={{ x: 'max-content' }}
        style={{ marginTop: block.title ? 8 : 0 }}
      />
    </div>
  );
};

const ListBlockView: React.FC<{
  block: Extract<Block, { type: 'list' }>;
}> = ({ block }) => (
  <div>
    {block.title && (
      <Typography.Text type="secondary">{block.title}</Typography.Text>
    )}
    <List
      size="small"
      dataSource={block.items}
      style={{ marginTop: block.title ? 4 : 0 }}
      renderItem={(item) => (
        <List.Item
          extra={item.tag ? <Tag>{item.tag}</Tag> : undefined}
          style={{ paddingInline: 0 }}
        >
          <List.Item.Meta
            title={item.title}
            description={item.description}
          />
        </List.Item>
      )}
    />
  </div>
);

const BlockView: React.FC<{ block: Block }> = ({ block }) => {
  if (block.type === 'stats') return <StatsBlock block={block} />;
  if (block.type === 'table') return <TableBlockView block={block} />;
  if (block.type === 'list') return <ListBlockView block={block} />;
  if (block.type === 'callout') {
    return (
      <Alert
        type={block.tone ?? 'info'}
        showIcon
        title={block.title}
        description={block.content}
      />
    );
  }
  return <XMarkdown>{block.content}</XMarkdown>;
};

/** 把模型返回的 schema 渲染成真实的后台界面 */
const SchemaRenderer: React.FC<{ schema: UISchema }> = ({ schema }) => {
  const { styles } = useStyles();

  return (
    <div className={styles.previewBody}>
      <Typography.Title level={4} style={{ margin: 0 }}>
        {schema.title}
      </Typography.Title>
      {schema.subtitle && (
        <Typography.Paragraph type="secondary" style={{ margin: 0 }}>
          {schema.subtitle}
        </Typography.Paragraph>
      )}
      <Flex vertical gap={16} className={styles.blocks}>
        {schema.blocks.map((block) => (
          <BlockView key={JSON.stringify(block)} block={block} />
        ))}
      </Flex>
    </div>
  );
};

export default SchemaRenderer;
