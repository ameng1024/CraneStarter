import { RobotOutlined, UserOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { Bubble, CodeHighlighter, Sender, XProvider } from '@ant-design/x';
import type {
  BubbleItemType,
  BubbleListProps,
} from '@ant-design/x/es/bubble/interface';
import XMarkdown from '@ant-design/x-markdown';
import { DeepSeekChatProvider, XRequest, useXChat } from '@ant-design/x-sdk';
import {
  Avatar,
  Button,
  Empty,
  Segmented,
  Skeleton,
  Tag,
  theme,
  Typography,
} from 'antd';
import React, { useMemo, useState } from 'react';

import { getToken } from '@/services/crane/http';

import { parseSchema } from './parse';
import SchemaRenderer from './renderer';
import { useStyles } from './style';
import type { ChatMessage } from './types';

const createProvider = () =>
  new DeepSeekChatProvider({
    request: XRequest('/admin/api/v1/ai/chat', {
      manual: true,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${getToken()}`,
      },
      params: { scenario: 'ui', stream: true },
    }),
  });

const QUICK_PROMPTS = [
  '做一个本月订单概览，带 GMV、单量、退款率',
  '生成一张用户反馈列表，含状态和提交时间',
  '给我一个发布公告前的确认页',
];

/** 把代码块从对话气泡里去掉，界面只在右侧预览区呈现 */
const stripFence = (content: string) =>
  content
    .replace(/```json[\s\S]*?(```|$)/gi, '')
    .replace(/```[\s\S]*?(```|$)/gi, '')
    .trim();

const roleConfig: BubbleListProps['role'] = {
  user: {
    placement: 'end',
    avatar: <Avatar icon={<UserOutlined />} />,
  },
  ai: {
    placement: 'start',
    avatar: (
      <Avatar
        style={{
          background: 'transparent',
          fontSize: 20,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        🤖
      </Avatar>
    ),
    contentRender: (content: string, info: { status?: string }) => {
      const text = stripFence(content);
      const streaming =
        info?.status === 'loading' || info?.status === 'updating';
      if (text) return <XMarkdown>{text}</XMarkdown>;
      if (streaming) {
        return <Typography.Text type="secondary">正在搭界面…</Typography.Text>;
      }
      return (
        <Typography.Text type="secondary">
          界面已生成，见右侧预览
        </Typography.Text>
      );
    },
  },
};

const GenPage: React.FC = () => {
  const { styles } = useStyles();
  const { token } = theme.useToken();
  const [input, setInput] = useState('');
  const [view, setView] = useState<'preview' | 'json'>('preview');

  const provider = useMemo(() => createProvider() as any, []);
  const { messages, onRequest, abort, isRequesting } = useXChat<any, ChatMessage>(
    {
      provider,
      requestFallback: (
        _params: Record<string, unknown>,
        info: { error?: Error },
      ) => ({
        role: 'assistant',
        content: `调用失败：${info.error?.message ?? '请检查后端 DEEPSEEK_API_KEY'}`,
      }),
    },
  );

  const send = (content: string) => {
    const text = content.trim();
    if (!text || isRequesting) return;
    setInput('');
    onRequest({ messages: [{ role: 'user', content: text }] });
  };

  const lastAssistant = useMemo(
    () =>
      [...messages]
        .reverse()
        .find((item) => (item.message as ChatMessage)?.role === 'assistant'),
    [messages],
  );
  const lastContent = (lastAssistant?.message as ChatMessage)?.content ?? '';
  const parsed = useMemo(() => parseSchema(lastContent), [lastContent]);

  const bubbleItems = useMemo<BubbleItemType[]>(
    () =>
      messages.map((item) => {
        const message = item.message as ChatMessage;
        return {
          key: item.id,
          role: message.role === 'assistant' ? 'ai' : 'user',
          content: message.content,
          loading: item.status === 'loading',
          status: item.status,
        } as BubbleItemType;
      }),
    [messages],
  );

  const hasMessages = messages.length > 0;

  return (
    <PageContainer
      ghost
      childrenContentStyle={{
        padding: 0,
        height: 'calc(100vh - 202px)',
      }}
    >
      <XProvider>
        <div className={styles.layout}>
          <div className={styles.chat}>
            <div className={styles.chatHeader}>
              <div>
                <Typography.Text strong>用一句话搭界面</Typography.Text>
                <br />
                <Typography.Text type="secondary" style={{ fontSize: 12 }}>
                  低频场景不写页面，让模型产出 schema 直接渲染
                </Typography.Text>
              </div>
              <Tag color="geekblue">deepseek-chat</Tag>
            </div>

            <div className={styles.messages}>
              {hasMessages ? (
                <Bubble.List
                  items={bubbleItems}
                  role={roleConfig}
                  autoScroll
                />
              ) : (
                <div className={styles.empty}>
                  <Typography.Paragraph type="secondary" style={{ margin: 0 }}>
                    描述一个后台场景，右侧会实时渲染出对应界面。生成结果只是结构化描述，随时可以重来。
                  </Typography.Paragraph>
                  <div className={styles.quick}>
                    {QUICK_PROMPTS.map((prompt) => (
                      <Button
                        key={prompt}
                        size="small"
                        onClick={() => send(prompt)}
                      >
                        {prompt}
                      </Button>
                    ))}
                  </div>
                </div>
              )}
            </div>

            <div className={styles.composer}>
              <Sender
                value={input}
                onChange={setInput}
                loading={isRequesting}
                onSubmit={send}
                onCancel={abort}
                placeholder="例如：做一个工单列表，带优先级和处理人"
                autoSize={{ minRows: 2, maxRows: 6 }}
              />
            </div>
          </div>

          <div className={styles.preview}>
            <div className={styles.previewHeader}>
              <Typography.Text strong>预览</Typography.Text>
              <Segmented
                size="small"
                value={view}
                onChange={(value) => setView(value as 'preview' | 'json')}
                options={[
                  { label: '预览', value: 'preview' },
                  { label: 'JSON', value: 'json' },
                ]}
              />
            </div>

            <div className={styles.previewContent}>
              {parsed.schema ? (
                view === 'preview' ? (
                  <SchemaRenderer schema={parsed.schema} />
                ) : (
                  <CodeHighlighter lang="json">
                    {parsed.json ?? ''}
                  </CodeHighlighter>
                )
              ) : isRequesting ? (
                <div className={styles.centered}>
                  <RobotOutlined
                    style={{ fontSize: 28, color: token.colorPrimary }}
                  />
                  <Typography.Text type="secondary">
                    正在生成界面…
                  </Typography.Text>
                  <Skeleton active paragraph={{ rows: 4 }} title={false} />
                </div>
              ) : (
                <div className={styles.centered}>
                  <Empty
                    image={Empty.PRESENTED_IMAGE_SIMPLE}
                    description={
                      hasMessages
                        ? (parsed.error ?? '暂时没有可渲染的界面')
                        : '左侧发一句话，这里会渲染出界面'
                    }
                  />
                </div>
              )}
            </div>
          </div>
        </div>
      </XProvider>
    </PageContainer>
  );
};

export default GenPage;
