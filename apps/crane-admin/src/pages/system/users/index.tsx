import {
  DownloadOutlined,
  EllipsisOutlined,
  PlusOutlined,
  UserOutlined,
} from '@ant-design/icons';
import { QueryState } from '@/components/QueryState';
import { PageContainer } from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import { useModel } from '@umijs/max';
import {
  App,
  Avatar,
  Button,
  Card,
  Col,
  Dropdown,
  Empty,
  Input,
  List,
  Row,
  Segmented,
  Select,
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
  logoutUserEverywhere,
  type ManagedUser,
  resetUserPassword,
  setUserStatus,
  updateUser,
  type UserSortField,
} from '@/services/crane/user';
import { listRoles } from '@/services/crane/rbac';
import ResetPasswordModal from './components/ResetPasswordModal';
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

const roleTag = (
  role: ManagedUser['role'],
  roleMap: Record<string, string>,
) =>
  role === 'admin' ? (
    <Tag color="gold">系统管理员</Tag>
  ) : role === 'user' ? (
    <Tag color="blue">普通用户</Tag>
  ) : (
    <Tag color="purple">{roleMap[role] || role}</Tag>
  );

const csvCell = (value: unknown) => {
  const text = value === null || value === undefined ? '' : String(value);
  return `"${text.replace(/"/g, '""')}"`;
};

const UserManagement: FC = () => {
  const { styles } = useStyles();
  const { message, modal } = App.useApp();
  const { initialState } = useModel('@@initialState');
  const currentUserId = initialState?.currentUser?.userid;

  const [page, setPage] = useState(1);
  const [pageSize, setPageSize] = useState(10);
  const [keyword, setKeyword] = useState('');
  const [role, setRole] = useState<string | undefined>();
  const [sort, setSort] = useState<UserSortField>('created_at');
  const [order, setOrder] = useState<'asc' | 'desc'>('desc');

  const [modalOpen, setModalOpen] = useState(false);
  const [editing, setEditing] = useState<ManagedUser | undefined>();
  const [resetting, setResetting] = useState<ManagedUser | undefined>();
  const [exporting, setExporting] = useState(false);

  const queryClient = useQueryClient();
  const queryKey = ['system-users', page, pageSize, keyword, role, sort, order];

  const usersQuery = useQuery({
    queryKey,
    queryFn: () => listUsers({ page, pageSize, keyword, role, sort, order }),
  });
  const { data, isLoading } = usersQuery;

  const rolesQuery = useQuery({
    queryKey: ['role-options'],
    queryFn: listRoles,
    staleTime: 60_000,
  });
  const roleList = rolesQuery.data?.list ?? [];
  const roleMap = Object.fromEntries(
    roleList.map((item) => [item.code, item.name]),
  );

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

  const statusMutation = useMutation({
    mutationFn: ({ id, disabled }: { id: string; disabled: boolean }) =>
      setUserStatus(id, disabled),
    onSuccess: (_data, variables) => {
      message.success(
        variables.disabled ? '账号已禁用，登录态已失效' : '账号已启用',
      );
      refresh();
    },
    onError: (err: Error) => {
      message.error(err.message || '操作失败');
    },
  });

  const logoutAllMutation = useMutation({
    mutationFn: logoutUserEverywhere,
    onSuccess: () => {
      message.success('已强制该用户在全部设备下线');
    },
    onError: (err: Error) => {
      message.error(err.message || '操作失败');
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

  const submitResetPassword = async (password: string) => {
    if (!resetting) return;
    await resetUserPassword(resetting.id, password);
    message.success('密码已重置，该用户需要用新密码重新登录');
    setResetting(undefined);
    refresh();
  };

  const confirmDelete = (item: ManagedUser) => {
    modal.confirm({
      title: '删除用户',
      content: `确定删除「${item.nickname || item.username}」吗？该操作不可恢复，用户名与邮箱会被释放以便重新注册。`,
      okText: '删除',
      okButtonProps: { danger: true },
      cancelText: '取消',
      onOk: () => removeMutation.mutateAsync(item.id),
    });
  };

  const confirmToggleStatus = (item: ManagedUser) => {
    const next = !item.disabled;
    modal.confirm({
      title: next ? '禁用账号' : '启用账号',
      content: next
        ? `禁用后「${item.nickname || item.username}」将立即退出登录且无法再登录，直到你重新启用。`
        : `启用后「${item.nickname || item.username}」可以重新登录。`,
      okText: next ? '禁用' : '启用',
      okButtonProps: next ? { danger: true } : undefined,
      cancelText: '取消',
      onOk: () => statusMutation.mutateAsync({ id: item.id, disabled: next }),
    });
  };

  const confirmLogoutAll = (item: ManagedUser) => {
    modal.confirm({
      title: '强制下线',
      content: `让「${item.nickname || item.username}」在所有设备上立即退出登录，密码不变。`,
      okText: '强制下线',
      cancelText: '取消',
      onOk: () => logoutAllMutation.mutateAsync(item.id),
    });
  };

  /** 按当前筛选条件导出全部账号（循环翻页，最多 2000 条） */
  const exportCsv = async () => {
    setExporting(true);
    try {
      const pageSizeForExport = 100;
      const rows: ManagedUser[] = [];
      let current = 1;
      while (rows.length < Math.min(total || 0, 2000)) {
        const result = await listUsers({
          page: current,
          pageSize: pageSizeForExport,
          keyword,
          role,
          sort,
          order,
        });
        rows.push(...result.list);
        if (result.list.length < pageSizeForExport) break;
        current += 1;
      }

      const header = [
        '用户名',
        '昵称',
        '邮箱',
        '角色',
        '状态',
        '注册时间',
        '最近登录',
        '最近登录 IP',
      ];
      const lines = rows.map((item) =>
        [
          item.username,
          item.nickname,
          item.email,
          roleMap[item.role] ||
            (item.role === 'admin' ? '系统管理员' : '普通用户'),
          item.disabled ? '已禁用' : '正常',
          item.created_at,
          item.last_login_at || '从未登录',
          item.last_login_ip,
        ]
          .map(csvCell)
          .join(','),
      );
      const csv = `\uFEFF${header.map(csvCell).join(',')}\n${lines.join('\n')}`;
      const blob = new Blob([csv], { type: 'text/csv;charset=utf-8' });
      const url = URL.createObjectURL(blob);
      const link = document.createElement('a');
      link.href = url;
      link.download = `crane-users-${dayjs().format('YYYYMMDD-HHmm')}.csv`;
      link.click();
      URL.revokeObjectURL(url);
      message.success(`已导出 ${rows.length} 个账号`);
    } catch (err) {
      message.error(err instanceof Error ? err.message : '导出失败');
    } finally {
      setExporting(false);
    }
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
      <Select
        allowClear
        placeholder="全部角色"
        style={{ width: 132 }}
        value={role}
        onChange={(value) => {
          setRole(value);
          setPage(1);
        }}
        options={roleList.map((item) => ({
          label: item.name,
          value: item.code,
        }))}
      />
      <Select
        style={{ width: 148 }}
        value={sort}
        onChange={(value) => {
          setSort(value);
          setPage(1);
        }}
        options={[
          { label: '按注册时间', value: 'created_at' },
          { label: '按最近登录', value: 'last_login_at' },
          { label: '按用户名', value: 'username' },
        ]}
      />
      <Segmented
        value={order}
        onChange={(value) => {
          setOrder(value as 'asc' | 'desc');
          setPage(1);
        }}
        options={[
          { label: '倒序', value: 'desc' },
          { label: '正序', value: 'asc' },
        ]}
      />
      <Button icon={<DownloadOutlined />} loading={exporting} onClick={exportCsv}>
        导出
      </Button>
      <Button type="primary" icon={<PlusOutlined />} onClick={openCreate}>
        新建用户
      </Button>
    </div>
  );

  return (
    <PageContainer subTitle="管理系统管理员与普通用户账号">
      <div className={styles.standardList}>
        {data && (
          <Card variant="borderless">
            <Row>
              <Col sm={8} xs={24}>
                <Info title="当前筛选账号" value={`${total} 人`} bordered />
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
        )}

        <Card
          className={styles.listCard}
          variant="borderless"
          title="用户列表"
          style={{ marginTop: 24 }}
          styles={{ body: { padding: '0 32px 40px 32px' } }}
          extra={extraContent}
        >
          <QueryState label="角色选项" query={rolesQuery} />
          <QueryState label="用户列表" query={usersQuery}>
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
                      <Dropdown
                        key="more"
                        trigger={['click']}
                        menu={{
                          items: [
                            {
                              key: 'reset-password',
                              label: '重置密码',
                            },
                            {
                              key: 'toggle-status',
                              label: item.disabled ? '启用账号' : '禁用账号',
                              danger: !item.disabled,
                              disabled: isSelf,
                            },
                            {
                              key: 'logout-all',
                              label: '强制下线',
                              disabled: isSelf,
                            },
                            { type: 'divider' as const },
                            {
                              key: 'delete',
                              label: '删除用户',
                              danger: true,
                              disabled: isSelf,
                            },
                          ],
                          onClick: ({ key, domEvent }) => {
                            domEvent.stopPropagation();
                            if (key === 'reset-password') setResetting(item);
                            if (key === 'toggle-status') confirmToggleStatus(item);
                            if (key === 'logout-all') confirmLogoutAll(item);
                            if (key === 'delete') confirmDelete(item);
                          },
                        }}
                      >
                        <Button type="link" icon={<EllipsisOutlined />}>
                          更多
                        </Button>
                      </Dropdown>,
                    ]}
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
                          {roleTag(item.role, roleMap)}
                          {item.disabled && <Tag color="red">已禁用</Tag>}
                          {isSelf && <Tag>当前账号</Tag>}
                        </div>
                      }
                      description={
                        <span className={styles.username}>
                          @{item.username} · {item.email}
                        </span>
                      }
                    />
                    <div className={styles.listContent}>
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
                            ? `${dayjs(item.last_login_at).format(
                                'YYYY-MM-DD HH:mm',
                              )}${
                                item.last_login_ip
                                  ? ` · ${item.last_login_ip}`
                                  : ''
                              }`
                            : '从未登录'}
                        </p>
                      </div>
                    </div>
                  </List.Item>
                );
              }}
            />
          </QueryState>
        </Card>
      </div>

      <UserFormModal
        key={editing?.id || 'create'}
        open={modalOpen}
        current={editing}
        roleDisabled={editing?.id === currentUserId}
        roleOptions={
          roleList.length
            ? roleList.map((item) => ({ label: item.name, value: item.code }))
            : undefined
        }
        onCancel={() => {
          setModalOpen(false);
          setEditing(undefined);
        }}
        onSubmit={handleSubmit}
      />

      <ResetPasswordModal
        key={resetting?.id || 'reset'}
        open={Boolean(resetting)}
        user={resetting}
        onCancel={() => setResetting(undefined)}
        onSubmit={submitResetPassword}
      />
    </PageContainer>
  );
};

export default UserManagement;
