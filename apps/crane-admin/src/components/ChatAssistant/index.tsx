import { UserOutlined } from '@ant-design/icons';
import {
  Bubble,
  Conversations,
  Prompts,
  Sender,
  Think,
  Welcome,
  XProvider,
} from '@ant-design/x';
import type {
  BubbleItemType,
  BubbleListProps,
} from '@ant-design/x/es/bubble/interface';
import XMarkdown from '@ant-design/x-markdown';
import '@ant-design/x-markdown/es/XMarkdown/index.css';
import { useXChat } from '@ant-design/x-sdk';
import { Avatar, theme } from 'antd';
import React, { useCallback, useMemo, useRef, useState } from 'react';

import type { ConversationItem, ParsedMessage } from './data';
import { createChatProvider } from './service';
import { useStyles } from './style';

const QUICK_PROMPTS = [
  '这个后台都有哪些管理能力？',
  '现在还有几条意见反馈待处理？',
  '「生成界面」是怎么工作的？',
  '用户和权限是怎么设计的？',
];

const parser = (message: { content: string; role: string }): ParsedMessage => {
  const { content, role } = message;
  if (role !== 'assistant') return { role: 'user', content };

  const trimmed = content.trimStart();

  const fullMatch = trimmed.match(/^<think>([\s\S]*?)<\/think>([\s\S]*)$/);
  if (fullMatch) {
    return {
      role: 'assistant',
      thinkContent: fullMatch[1],
      content: fullMatch[2].trimStart(),
    };
  }

  const partialMatch = trimmed.match(/^<think>([\s\S]*)$/);
  if (partialMatch) {
    return { role: 'assistant', thinkContent: partialMatch[1], content: '' };
  }

  return { role: 'assistant', content };
};

const STREAMING_ACTIVE = { hasNextChunk: true, enableAnimation: true };
const STREAMING_IDLE = { hasNextChunk: false, enableAnimation: true };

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
          fontSize: 22,
          display: 'flex',
          alignItems: 'center',
          justifyContent: 'center',
        }}
      >
        🤖
      </Avatar>
    ),
    typing: { effect: 'typing', step: 2, interval: 20 },
    contentRender: (
      content: string,
      info: { status?: string; loading?: boolean },
    ) => {
      if (info?.loading || !content) return undefined;
      return (
        <XMarkdown
          streaming={
            info?.status === 'updating' ? STREAMING_ACTIVE : STREAMING_IDLE
          }
        >
          {content}
        </XMarkdown>
      );
    },
  },
};

const DEFAULT_CONVERSATIONS: ConversationItem[] = [
  { key: 'default', label: '💬 新对话', group: '今天', isDraft: true },
];

const ChatAssistant: React.FC = () => {
  const { styles } = useStyles();
  const { token } = theme.useToken();
  const promptItems = useMemo(
    () =>
      QUICK_PROMPTS.map((label, index) => ({
        key: String(index),
        label,
        icon: <span className={styles.promptIndex}>{index + 1}</span>,
      })),
    [styles.promptIndex],
  );
  const idCounter = useRef(0);
  const generateId = useCallback(() => `conv-${++idCounter.current}`, []);

  const [conversations, setConversations] = useState<ConversationItem[]>(
    DEFAULT_CONVERSATIONS,
  );
  const [activeKey, setActiveKey] = useState<string>('default');
  const [inputValue, setInputValue] = useState('');

  const provider = useMemo(() => createChatProvider() as any, []);
  const { onRequest, abort, isRequesting, parsedMessages } = useXChat<
    any,
    ParsedMessage
  >({
    provider,
    conversationKey: activeKey,
    parser,
    requestPlaceholder: { role: 'assistant', content: '' },
  });

  const sendMessage = (content: string) => {
    const text = content.trim();
    if (!text || isRequesting) return;
    setInputValue('');
    setConversations((prev) =>
      prev.map((c) =>
        c.key === activeKey && c.isDraft
          ? { ...c, label: content.slice(0, 20), isDraft: false }
          : c,
      ),
    );
    onRequest({ messages: [{ role: 'user', content: text }] });
  };

  const newChat = () => {
    const key = generateId();
    setConversations((prev) => [
      { key, label: '新对话', group: '今天', isDraft: true },
      ...prev,
    ]);
    setActiveKey(key);
  };

  const bubbleItems = useMemo<BubbleItemType[]>(
    () =>
      parsedMessages.map((msg) => {
        const parsed = msg.message as ParsedMessage;
        const isAI = parsed.role === 'assistant';
        const thinkContent =
          parsed.role === 'assistant' ? parsed.thinkContent : undefined;

        const item: BubbleItemType = {
          key: msg.id,
          role: isAI ? 'ai' : 'user',
          content: parsed.content,
          loading: isAI && msg.status === 'loading',
          status: msg.status,
        };

        if (isAI && thinkContent) {
          item.header = <Think>{thinkContent}</Think>;
        }

        return item;
      }),
    [parsedMessages],
  );

  const hasMessages = parsedMessages.length > 0;

  return (
    <XProvider>
      <div className={styles.root}>
        <div className={styles.sidebar}>
          <Conversations
            items={conversations}
            activeKey={activeKey}
            onActiveChange={setActiveKey}
            groupable
            menu={(conversation) => ({
              items: [{ key: 'delete', label: '删除', danger: true }],
              onClick: ({ key }) => {
                if (key === 'delete') {
                  setConversations((prev) => {
                    const next = prev.filter((c) => c.key !== conversation.key);
                    if (next.length === 0) {
                      const key = generateId();
                      next.push({
                        key,
                        label: '💬 新对话',
                        group: '今天',
                        isDraft: true,
                      });
                      setActiveKey(key);
                    } else if (activeKey === conversation.key) {
                      setActiveKey(next[0]?.key ?? '');
                    }
                    return next;
                  });
                }
              },
            })}
            creation={{ onClick: newChat, label: '新建对话' }}
          />
        </div>

        <div className={styles.main}>
          {hasMessages && (
            <div className={styles.messages}>
              <Bubble.List
                items={bubbleItems}
                role={roleConfig}
                autoScroll
                styles={{ root: { maxWidth: 940 } }}
              />
            </div>
          )}

          {hasMessages ? (
            <div className={styles.footer}>
              <Sender
                value={inputValue}
                onChange={setInputValue}
                loading={isRequesting}
                onSubmit={sendMessage}
                onCancel={abort}
                placeholder="输入消息，按 Enter 发送..."
                autoSize={{ minRows: 4, maxRows: 8 }}
                style={{ maxWidth: 940, width: '100%' }}
                styles={{ input: { paddingBlock: 0 } }}
              />
            </div>
          ) : (
            <div className={styles.emptyState}>
              <div className={styles.emptyInner}>
                <Welcome
                  variant="borderless"
                  style={{ padding: 0 }}
                  icon={
                    <img
                      className={styles.brandIcon}
                      src="/crane-logo.png"
                      alt="CraneStarter"
                    />
                  }
                  title="你好，我是 CraneStarter 助手"
                  description="后台的能力、配置、排障和数据口径都可以直接问；想把一句话变成界面，去「生成界面」试试。"
                />
                <Prompts
                  title="常用问题"
                  vertical
                  items={promptItems}
                  onItemClick={({ data }) => sendMessage(String(data.label))}
                  styles={{
                    root: {
                      padding: token.padding,
                      background: token.colorFillQuaternary,
                      borderRadius: token.borderRadiusLG,
                    },
                    item: {
                      paddingInline: 0,
                      border: 'none',
                      background: 'transparent',
                    },
                  }}
                />
              </div>
              <div className={styles.emptyComposer}>
                <Sender
                  value={inputValue}
                  onChange={setInputValue}
                  loading={isRequesting}
                  onSubmit={sendMessage}
                  onCancel={abort}
                  placeholder="输入消息，按 Enter 发送..."
                  autoSize={{ minRows: 3, maxRows: 8 }}
                  style={{ maxWidth: 940, width: '100%' }}
                  styles={{ input: { paddingBlock: 0 } }}
                />
              </div>
            </div>
          )}
        </div>
      </div>
    </XProvider>
  );
};

export default ChatAssistant;
