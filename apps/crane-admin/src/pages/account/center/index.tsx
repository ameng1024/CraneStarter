import { QueryState } from '@/components/QueryState';
import {
  ClockCircleOutlined,
  ClusterOutlined,
  ContactsOutlined,
  HomeOutlined,
  MailOutlined,
  PlusOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { GridContent } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Avatar,
  Card,
  Col,
  Divider,
  Flex,
  Input,
  type InputRef,
  Row,
  Tag,
} from 'antd';
import React, { useMemo, useRef, useState } from 'react';
import { getAccountOverview, updateProfile } from '@/services/crane/account';
import type { ProfileTag } from '@/services/crane/types';
import useStyles from './Center.style';
import Applications from './components/Applications';
import Articles from './components/Articles';
import Projects from './components/Projects';
import type { tabKeyType } from './data.d';
import { demoTotal } from './demoData';

const operationTabList = [
  {
    key: 'articles',
    tab: (
      <span>
        文章 <span style={{ fontSize: 14 }}>({demoTotal.articles})</span>
      </span>
    ),
  },
  {
    key: 'applications',
    tab: (
      <span>
        应用 <span style={{ fontSize: 14 }}>({demoTotal.applications})</span>
      </span>
    ),
  },
  {
    key: 'projects',
    tab: (
      <span>
        项目 <span style={{ fontSize: 14 }}>({demoTotal.projects})</span>
      </span>
    ),
  },
];

const TagList: React.FC<{
  tags: ProfileTag[];
  onChange: (tags: ProfileTag[]) => void;
  saving?: boolean;
}> = ({ tags, onChange, saving }) => {
  const { message } = App.useApp();
  const { styles } = useStyles();
  const ref = useRef<InputRef | null>(null);
  const [inputVisible, setInputVisible] = useState(false);
  const [inputValue, setInputValue] = useState('');

  const showInput = () => {
    if (saving) return;
    setInputVisible(true);
    requestAnimationFrame(() => ref.current?.focus());
  };

  const handleConfirm = () => {
    const label = inputValue.trim();
    setInputVisible(false);
    setInputValue('');
    if (!label || saving) return;
    if (tags.some((tag) => tag.label === label)) {
      message.warning('标签已存在');
      return;
    }
    onChange([...tags, { key: `tag-${Date.now()}`, label }]);
  };

  return (
    <div className={styles.tags}>
      <div className={styles.tagsTitle}>标签</div>
      <Flex wrap gap="small">
        {tags.map((item) => (
          <Tag
            key={item.key}
            closable={!saving}
            onClose={(event) => {
              event.preventDefault();
              onChange(tags.filter((tag) => tag.key !== item.key));
            }}
          >
            {item.label}
          </Tag>
        ))}
        {inputVisible ? (
          <Input
            ref={ref}
            data-testid="tag-input"
            size="small"
            style={{ width: 96 }}
            value={inputValue}
            maxLength={12}
            onChange={(event) => setInputValue(event.target.value)}
            onBlur={handleConfirm}
            onPressEnter={handleConfirm}
          />
        ) : (
          <Tag
            data-testid="tag-add"
            hidden={saving}
            onClick={showInput}
            style={{ borderStyle: 'dashed', cursor: 'pointer' }}
          >
            <PlusOutlined />
          </Tag>
        )}
      </Flex>
    </div>
  );
};

const UserInfo: React.FC<{
  title?: string;
  team?: string;
  location?: string;
}> = ({ title, team, location }) => {
  const { styles } = useStyles();
  return (
    <div className={styles.detail}>
      <p>
        <ContactsOutlined style={{ marginRight: 8 }} />
        {title || '未填写职位'}
      </p>
      <p>
        <ClusterOutlined style={{ marginRight: 8 }} />
        {team || '暂未加入团队'}
      </p>
      <p>
        <HomeOutlined style={{ marginRight: 8 }} />
        {location || '未填写所在地'}
      </p>
    </div>
  );
};

const AccountMeta: React.FC<{
  username?: string;
  email?: string;
  createdAt?: string;
}> = ({ username, email, createdAt }) => {
  const { styles } = useStyles();
  return (
    <div className={styles.detail}>
      <p>
        <UserOutlined style={{ marginRight: 8 }} />
        {username || '-'}
      </p>
      <p>
        <MailOutlined style={{ marginRight: 8 }} />
        {email || '-'}
      </p>
      <p>
        <ClockCircleOutlined style={{ marginRight: 8 }} />
        注册于 {createdAt || '-'}
      </p>
    </div>
  );
};

const TabContent: React.FC<{ tabValue: tabKeyType }> = ({ tabValue }) => {
  if (tabValue === 'projects') {
    return <Projects />;
  }
  if (tabValue === 'applications') {
    return <Applications />;
  }
  if (tabValue === 'articles') {
    return <Articles />;
  }
  return null;
};

const Center: React.FC = () => {
  const { styles } = useStyles();
  const { message } = App.useApp();
  const queryClient = useQueryClient();
  const [tabKey, setTabKey] = useState<tabKeyType>('articles');

  const overviewQuery = useQuery({
    queryKey: ['account-overview'],
    queryFn: getAccountOverview,
  });
  const profile = overviewQuery.data?.profile;

  const { mutate: saveProfile, isPending: savingTags } = useMutation({
    mutationFn: updateProfile,
    onSuccess: () => {
      message.success('标签已更新');
      queryClient.invalidateQueries({ queryKey: ['account-overview'] });
    },
    onError: (error: Error) => message.error(error.message),
  });

  const location = useMemo(() => {
    if (!profile) return '';
    const region = [profile.province, profile.city].filter(Boolean).join(' ');
    return [region, profile.address].filter(Boolean).join(' ');
  }, [profile]);

  return (
    <GridContent>
      <Row gutter={24}>
        <Col lg={7} md={24}>
          <QueryState label="个人资料" query={overviewQuery}>
            <Card variant="borderless" style={{ marginBottom: 24 }}>
              {profile && (
                <>
                  <div className={styles.avatarHolder}>
                    <Avatar
                      size={104}
                      src={profile.avatar || undefined}
                      style={{ marginBottom: 20, fontSize: 40 }}
                    >
                      {(profile.nickname || profile.username).slice(0, 1)}
                    </Avatar>
                    <div className={styles.name}>
                      {profile.nickname || profile.username}
                    </div>
                    <div>{profile.signature || '这个人很懒，什么都没留下'}</div>
                  </div>
                  <UserInfo
                    title={profile.title}
                    team={profile.team}
                    location={location}
                  />
                  <Divider dashed />
                  <TagList
                    tags={profile.tags || []}
                    saving={savingTags || overviewQuery.isError}
                    onChange={(tags) => saveProfile({ tags })}
                  />
                  <Divider style={{ marginTop: 16 }} dashed />
                  <AccountMeta
                    username={profile.username}
                    email={profile.email}
                    createdAt={profile.created_at}
                  />
                </>
              )}
            </Card>
          </QueryState>
        </Col>
        <Col lg={17} md={24}>
          <Card
            className={styles.tabsCard}
            variant="borderless"
            title="示例内容"
            tabList={operationTabList}
            activeTabKey={tabKey}
            onTabChange={(key: string) => setTabKey(key as tabKeyType)}
          >
            <TabContent tabValue={tabKey} />
          </Card>
        </Col>
      </Row>
    </GridContent>
  );
};

export default Center;
