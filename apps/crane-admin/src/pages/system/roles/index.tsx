import { QueryState } from '@/components/QueryState';
import {
  CheckOutlined,
  DeleteOutlined,
  EditOutlined,
  KeyOutlined,
  PlusOutlined,
  SafetyCertificateOutlined,
} from '@ant-design/icons';
import {
  ModalForm,
  PageContainer,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Checkbox,
  Descriptions,
  Drawer,
  Empty,
  Space,
  Table,
  Tag,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import dayjs from 'dayjs';
import { useState } from 'react';
import {
  createRole,
  deleteRole,
  getPermissionCatalog,
  setRolePermissions,
  updateRole,
  type Role,
} from '@/services/crane/rbac';

const { Text } = Typography;

const Roles = () => {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();

  const [editing, setEditing] = useState<Role | undefined>();
  const [creating, setCreating] = useState(false);
  const [permissionTarget, setPermissionTarget] = useState<Role | undefined>();
  const [checked, setChecked] = useState<string[]>([]);
  const [saving, setSaving] = useState(false);

  const rolesQuery = useQuery({
    queryKey: ['permission-catalog'],
    queryFn: getPermissionCatalog,
  });
  const { data, isLoading } = rolesQuery;

  const refresh = () => {
    void queryClient.invalidateQueries({ queryKey: ['role-options'] });
    return queryClient.invalidateQueries({ queryKey: ['permission-catalog'] });
  };

  const deleteMutation = useMutation({
    mutationFn: deleteRole,
    onSuccess: () => {
      message.success('角色已删除');
      refresh();
    },
    onError: (err: Error) => message.error(err.message || '删除失败'),
  });

  const openPermissions = (role: Role) => {
    setPermissionTarget(role);
    setChecked(role.is_system ? [] : role.permissions);
  };

  const toggleGroup = (codes: string[], allChecked: boolean) => {
    setChecked((prev) => {
      const rest = prev.filter((code) => !codes.includes(code));
      return allChecked ? [...rest, ...codes] : rest;
    });
  };

  const savePermissions = async () => {
    if (!permissionTarget) return;
    setSaving(true);
    try {
      await setRolePermissions(permissionTarget.id, checked);
      message.success('权限已更新，最迟 30 秒内对所有在线账号生效');
      setPermissionTarget(undefined);
      refresh();
    } catch (err) {
      message.error((err as Error).message || '保存失败');
    } finally {
      setSaving(false);
    }
  };

  const columns: ColumnsType<Role> = [
    {
      title: '角色',
      dataIndex: 'name',
      render: (_, record) => (
        <Space orientation="vertical" size={0}>
          <Space size={6}>
            <Text strong>{record.name}</Text>
            {record.is_system && <Tag color="gold">内置</Tag>}
          </Space>
          <Text type="secondary" style={{ fontSize: 12 }}>
            {record.code}
          </Text>
        </Space>
      ),
    },
    {
      title: '成员',
      dataIndex: 'member_count',
      width: 100,
      render: (value: number) => `${value} 人`,
    },
    {
      title: '权限',
      dataIndex: 'permissions',
      width: 160,
      render: (value: string[], record) =>
        record.is_system ? (
          <Tag color="gold" icon={<SafetyCertificateOutlined />}>
            全部权限
          </Tag>
        ) : (
          <Text type="secondary">{value.length} 个权限点</Text>
        ),
    },
    {
      title: '说明',
      dataIndex: 'description',
      ellipsis: true,
      render: (value: string) => value || '—',
    },
    {
      title: '创建时间',
      dataIndex: 'created_at',
      width: 170,
      render: (value: string) => dayjs(value).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: '操作',
      key: 'action',
      width: 260,
      render: (_, record) => (
        <Space size={4}>
          <Button
            type="link"
            size="small"
            icon={<KeyOutlined />}
            disabled={record.is_system}
            onClick={() => openPermissions(record)}
          >
            权限
          </Button>
          <Button
            type="link"
            size="small"
            icon={<EditOutlined />}
            disabled={record.is_system}
            onClick={() => setEditing(record)}
          >
            编辑
          </Button>
          <Button
            type="link"
            size="small"
            danger
            icon={<DeleteOutlined />}
            disabled={record.is_system}
            onClick={() =>
              modal.confirm({
                title: `删除角色「${record.name}」？`,
                content:
                  record.member_count > 0
                    ? `该角色下还有 ${record.member_count} 个账号，需要先把账号改成别的角色。`
                    : '删除后无法恢复，已分配的权限会一并清除。',
                okText: '删除',
                okButtonProps: { danger: true },
                cancelText: '取消',
                onOk: () => deleteMutation.mutateAsync(record.id),
              })
            }
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  const groups = data?.groups ?? [];

  return (
    <PageContainer
      header={{
        title: '角色权限',
        subTitle: '按角色分配后台功能权限，账号在用户管理里绑定角色',
      }}
      extra={[
        <Button
          key="create"
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => setCreating(true)}
        >
          新建角色
        </Button>,
      ]}
    >
      <Card variant="borderless">
        <QueryState label="角色列表" query={rolesQuery}>
          <Table<Role>
            rowKey="id"
            loading={isLoading}
            columns={columns}
            dataSource={data?.roles ?? []}
            pagination={false}
          />
        </QueryState>
      </Card>

      <ModalForm<{ code: string; name: string; description?: string }>
        key={editing?.id || 'create-role'}
        title={editing ? '编辑角色' : '新建角色'}
        open={creating || Boolean(editing)}
        initialValues={
          editing
            ? { name: editing.name, description: editing.description }
            : undefined
        }
        modalProps={{ destroyOnClose: true }}
        onOpenChange={(open) => {
          if (!open) {
            setCreating(false);
            setEditing(undefined);
          }
        }}
        onFinish={async (values) => {
          try {
            if (editing) {
              await updateRole(editing.id, {
                name: values.name,
                description: values.description,
              });
              message.success('角色已更新');
            } else {
              await createRole({
                code: values.code,
                name: values.name,
                description: values.description,
              });
              message.success('角色已创建，接着去分配权限');
            }
            refresh();
            return true;
          } catch (err) {
            message.error((err as Error).message || '保存失败');
            return false;
          }
        }}
      >
        {!editing && (
          <ProFormText
            name="code"
            label="角色编码"
            placeholder="如 operator，账号 users.role 存的就是它"
            rules={[
              { required: true, message: '请输入角色编码' },
              {
                pattern: /^[a-z][a-z0-9_]{1,19}$/,
                message: '小写字母开头，仅含小写字母/数字/下划线，2-20 位',
              },
            ]}
          />
        )}
        <ProFormText
          name="name"
          label="角色名称"
          placeholder="如 运营"
          rules={[{ required: true, message: '请输入角色名称' }]}
        />
        <ProFormTextArea name="description" label="说明" />
      </ModalForm>

      <Drawer
        title={`分配权限${permissionTarget ? ` · ${permissionTarget.name}` : ''}`}
        size={520}
        open={Boolean(permissionTarget)}
        onClose={() => setPermissionTarget(undefined)}
        extra={
          <Space>
            <Button onClick={() => setPermissionTarget(undefined)}>取消</Button>
            <Button
              type="primary"
              icon={<CheckOutlined />}
              loading={saving}
              onClick={savePermissions}
            >
              保存
            </Button>
          </Space>
        }
      >
        <Space orientation="vertical" size={16} style={{ width: '100%' }}>
          <Text type="secondary">
            权限点由代码里的模块目录生成；勾选即授予，保存后最迟 30 秒生效。
          </Text>
          {groups.length === 0 && <Empty description="暂无权限点" />}
          {groups.map((group) => {
            const codes = group.permissions.map((item) => item.code);
            const allChecked = codes.every((code) => checked.includes(code));
            return (
              <Card
                key={group.key}
                size="small"
                title={group.name}
                extra={
                  <Checkbox
                    checked={allChecked}
                    indeterminate={
                      !allChecked && codes.some((code) => checked.includes(code))
                    }
                    onChange={(event) => toggleGroup(codes, event.target.checked)}
                  >
                    全选
                  </Checkbox>
                }
              >
                <Checkbox.Group
                  value={checked.filter((code) => codes.includes(code))}
                  onChange={(values) => {
                    setChecked((prev) => [
                      ...prev.filter((code) => !codes.includes(code)),
                      ...(values as string[]),
                    ]);
                  }}
                  options={group.permissions.map((item) => ({
                    label: item.name,
                    value: item.code,
                  }))}
                />
              </Card>
            );
          })}
          {permissionTarget?.is_system && (
            <Descriptions size="small" column={1}>
              <Descriptions.Item label="提示">
                内置超级管理员固定拥有全部权限，无需分配。
              </Descriptions.Item>
            </Descriptions>
          )}
        </Space>
      </Drawer>
    </PageContainer>
  );
};

export default Roles;
