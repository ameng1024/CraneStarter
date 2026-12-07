import { PlusOutlined, UserOutlined } from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useModel } from '@umijs/max';
import {
  Alert,
  App,
  Avatar,
  Button,
  Card,
  Col,
  Empty,
  Input,
  List,
  Modal,
  Row,
  Tag,
} from 'antd';
import dayjs from 'dayjs';
import type { FC } from 'react';
import { useState } from 'react';
import {
  type CreateUserPayload,
  createUser,
  deleteUser,
  listUsers,
  type ManagedUser,
  updateUser,
} from '@/services/crane/user';
import UserFormModal from './components/UserFormModal';
import useStyles from './style.style';

const { Search } = Input;

const Info: FC<{
  title: React.ReactNode;
  value: React.ReactNode;
  bordered?: boolean;
}> = ({ title, value, bordered }) => {
  const { styles } = useStyles();
  return (
    <div className={styles.headerInfo}>
      <span>{title}</span>
      <p>{value}</p>
      {bordered && <em />}
    </div>
  );
};

const roleTag = (role: ManagedUser['role']) =>
  role === 'admin' ? (
    <Tag color="gold">系统管理员</Tag>
  ) : (
    <Tag color="blue">普通用户</Tag>
  );

const UserManagement: FC = () => {
  const { styles } = useStyles();
  const { message } = App.useApp();
  const { initialState } = useModel('@@initialState');
  const currentUserId = initialState?.currentUser?.userid;

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [keyword, setKeyword] = useState('');
  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<ManagedUser | undefined>();

  const queryClient = useQueryClient();
  const queryKey = ['system-users', page, pageSize, keyword];

  const { data, isLoading, isError, error } = useQuery({
    queryKey,
    queryFn: () => listUsers({ page, pageSize, keyword }),
  });

  const refresh = () => {
    queryClient.invalidateQueries({ queryKey: ['system-users'] });
  };

  const removeMutation = useMutation({
    mutationFn: deleteUser,
    onSuccess: () => {
      message.success('用户已删除');
      refresh();
    },
    onError: (err: Error) => {
      message.error(err.message || '删除失败');
    },
  });

  const list = data?.list || [];
  const total = data?.total || 0;

  const openCreate = () => {
    setEditing(undefined);
    setModalOpen(true);
  };

  const openEdit = (item: ManagedUser) => {
    setEditing(item);
    setModalOpen(true);
  };

  const handleSubmit = async (
    values: CreateUserPayload | Omit<CreateUserPayload, 'password'>,
  ) => {
    if (editing) {
      await updateUser(editing.id, {
        username: values.username,
        email: values.email,
        role: values.role,
      });
      message.success('用户已更新');
    } else {
      await createUser(values as CreateUserPayload);
      message.success('用户已创建');
    }
    setModalOpen(false);
    setEditing(undefined);
    refresh();
  };

  const confirmDelete = (item: ManagedUser) => {
    Modal.confirm({
      title: '删除用户',
      content: `确定删除「${item.nickname || item.username}」吗？该操作不可恢复。`,
      okText: '删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: () => removeMutation.mutateAsync(item.id),
    });
  };

  const extraContent = (
    <div className={styles.extraContent}>
      <Search
        className={styles.extraContentSearch}
        placeholder="搜索用户名 / 昵称 / 邮箱"
        allowClear
        onSearch={(value) => {
          setKeyword(value.trim());
          setPage(1);
        }}
      />
      <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
        新建用户
      </Button>
    </div>
  );

  return (
    <PageContainer subTitle="管理系统管理员与普通用户账号">
      <div className={styles.standardList}>
        <Card variant="borderless">
          <Row>
            <Col sm={8} xs={24}>
              <Info title="用户总数" value={`${total} 人`} bordered />
            </Col>
            <Col sm={8} xs={24}>
              <Info
                title="系统管理员"
                value={`${data?.system_count ?? 0} 人`}
                bordered
              />
            </Col>
            <Col sm={8} xs={24}>
              <Info title="普通用户" value={`${data?.normal_count ?? 0} 人`} />
            </Col>
          </Row>
        </Card>

        <Card
          className={styles.listCard}
          variant="borderless"
          title="用户列表"
          style={{ marginTop: 24 }}
          styles={{ body: { padding: '0 32px 40px 32px' } }}
          extra={extraContent}
        >
          {isError && (
            <Alert
              type="error"
              showIcon
              style={{ marginTop: 16 }}
              title="用户列表加载失败"
              description={
                error instanceof Error ? error.message : '请稍后重试'
              }
            />
          )}
          <List
            size="large"
            rowKey="id"
            loading={isLoading}
            locale={{
              emptyText: <Empty description="暂无用户" />,
            }}
            pagination={{
              current: page,
              pageSize,
              total,
              showSizeChanger: true,
              showQuickJumper: true,
              showTotal: (count) => `共 ${count} 个账号`,
              onChange: (nextPage, nextPageSize) => {
                setPage(nextPage);
                setPageSize(nextPageSize);
              },
            }}
            dataSource={list}
            renderItem={(item) => {
              const isSelf = item.id === currentUserId;
              return (
                <List.Item
                  actions={[
                    <Button
                      key="edit"
                      type="link"
                      onClick={() => openEdit(item)}
                    >
                      编辑
                    </Button>,
                    !isSelf && (
                      <Button
                        key="delete"
                        type="link"
                        danger
                        onClick={() => confirmDelete(item)}
                      >
                        删除
                      </Button>
                    ),
                  ].filter(Boolean)}
                >
                  <List.Item.Meta
                    avatar={
                      item.avatar ? (
                        <Avatar src={item.avatar} size="large" />
                      ) : (
                        <Avatar size="large" icon={<UserOutlined />} />
                      )
                    }
                    title={
                      <div className={styles.userMeta}>
                        <span>{item.nickname || item.username}</span>
                        {roleTag(item.role)}
                        {isSelf && <Tag>当前账号</Tag>}
                      </div>
                    }
                    description={
                      <span className={styles.username}>
                        @{item.username} · {item.email}
                      </span>
                    }
                  />
                  <div>
                    <div className={styles.listContentItem}>
                      <span>注册时间</span>
                      <p>
                        {item.created_at
                          ? dayjs(item.created_at).format('YYYY-MM-DD HH:mm')
                          : '-'}
                      </p>
                    </div>
                    <div className={styles.listContentItem}>
                      <span>最近登录</span>
                      <p>
                        {item.last_login_at
                          ? dayjs(item.last_login_at).format('YYYY-MM-DD HH:mm')
                          : '从未登录'}
                      </p>
                    </div>
                  </div>
                </List.Item>
              );
            }}
          />
        </Card>
      </div>

      <UserFormModal
        key={editing?.id || 'create'}
        open={modalOpen}
        current={editing}
        roleDisabled={editing?.id === currentUserId}
        onCancel={() => {
          setModalOpen(false);
          setEditing(undefined);
        }}
        onSubmit={handleSubmit}
      />
    </PageContainer>
  );
};

export default UserManagement;
