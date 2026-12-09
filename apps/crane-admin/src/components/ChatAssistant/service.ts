import { DeepSeekChatProvider, XRequest } from '@ant-design/x-sdk';

import { getToken } from '@/services/crane/http';

/**
 * 对话统一走后端代理（/api/v1/ai/chat），密钥只在服务端。
 * scenario=chat 让后端注入普通问答的系统提示词。
 */
export const createChatProvider = () =>
  new DeepSeekChatProvider({
    request: XRequest('/admin/api/v1/ai/chat', {
      manual: true,
      headers: {
        'Content-Type': 'application/json',
        Authorization: `Bearer ${getToken()}`,
      },
      params: { scenario: 'chat', stream: true },
    }),
  });
