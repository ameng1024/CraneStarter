import { PageContainer } from '@ant-design/pro-components';
import React from 'react';

import ChatAssistant from '@/components/ChatAssistant';

const Welcome: React.FC = () => (
  <PageContainer
    ghost
    childrenContentStyle={{
      padding: 0,
      height: 'calc(100vh - 202px)',
      display: 'flex',
      flexDirection: 'column',
      overflow: 'hidden',
    }}
  >
    <ChatAssistant />
  </PageContainer>
);

export default Welcome;
