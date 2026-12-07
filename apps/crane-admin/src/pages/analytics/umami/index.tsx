import { ExportOutlined, ReloadOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { Button, Card, Space, Tag } from 'antd';
import type { FC } from 'react';
import { useState } from 'react';

const UMAMI_URL = process.env.UMAMI_URL || 'http://localhost:3002';
const UMAMI_DASHBOARD_URL =
  process.env.UMAMI_DASHBOARD_URL || `${UMAMI_URL}/share/<share-slug>`;

const UmamiPage: FC = () => {
  const [reloadKey, setReloadKey] = useState(0);

  return (
    <PageContainer
      subTitle={
        <Space size={8} wrap>
          <span>Umami 访问统计</span>
          <Tag color="blue">iframe 微应用</Tag>
          <Tag color="green">免登录只读</Tag>
        </Space>
      }
      extra={[
        <Button
          key="reload"
          icon={<ReloadOutlined />}
          onClick={() => setReloadKey((key) => key + 1)}
        >
          刷新
        </Button>,
        <Button
          key="open"
          type="primary"
          icon={<ExportOutlined />}
          href={UMAMI_DASHBOARD_URL}
          target="_blank"
          rel="noreferrer"
        >
          新窗口打开
        </Button>,
      ]}
    >
      <Card
        variant="borderless"
        styles={{ body: { padding: 0, overflow: 'hidden' } }}
      >
        <iframe
          key={reloadKey}
          src={UMAMI_DASHBOARD_URL}
          title="Umami 访问统计"
          allow="clipboard-read; clipboard-write"
          style={{
            display: 'block',
            width: '100%',
            height: 'calc(100vh - 210px)',
            minHeight: 640,
            border: 0,
            background: '#fff',
          }}
        />
      </Card>
    </PageContainer>
  );
};

export default UmamiPage;
