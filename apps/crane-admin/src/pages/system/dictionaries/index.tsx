import { QueryState } from '@/components/QueryState';
import {
  DeleteOutlined,
  EditOutlined,
  PlusOutlined,
  ReloadOutlined,
} from '@ant-design/icons';
import {
  ModalForm,
  PageContainer,
  ProFormDigit,
  ProFormSelect,
  ProFormText,
  ProFormTextArea,
} from '@ant-design/pro-components';
import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query';
import {
  App,
  Button,
  Card,
  Col,
  Empty,
  Input,
  List,
  Row,
  Space,
  Table,
  Tag,
  Typography,
} from 'antd';
import type { ColumnsType } from 'antd/es/table';
import dayjs from 'dayjs';
import { useState } from 'react';
import {
  createDictItem,
  createDictType,
  deleteDictItem,
  deleteDictType,
  listDictItems,
  listDictTypes,
  updateDictItem,
  updateDictType,
  type DictItem,
  type DictItemPayload,
  type DictType,
} from '@/services/crane/dictionary';

const { Text } = Typography;

const Dictionaries = () => {
  const { message, modal } = App.useApp();
  const queryClient = useQueryClient();

  const [keyword, setKeyword] = useState('');
  const [selected, setSelected] = useState<string>();
  const [typeKeyword, setTypeKeyword] = useState('');
  const [creatingType, setCreatingType] = useState(false);
  const [editingType, setEditingType] = useState<DictType | undefined>();
  const [editingItem, setEditingItem] = useState<DictItem | undefined>();
  const [creatingItem, setCreatingItem] = useState(false);

  const typesQuery = useQuery({
    queryKey: ['dict-types', typeKeyword],
    queryFn: () => listDictTypes(typeKeyword || undefined),
  });

  const types = typesQuery.data?.list ?? [];
  const activeType = types.find((item) => item.code === selected) ?? types[0];
  const activeCode = activeType?.code;

  const itemsQuery = useQuery({
    queryKey: ['dict-items', activeCode, keyword],
    queryFn: () => listDictItems(activeCode as string, { keyword: keyword || undefined }),
    enabled: Boolean(activeCode),
  });

  const refreshTypes = () =>
    queryClient.invalidateQueries({ queryKey: ['dict-types'] });
  const refreshItems = () =>
    queryClient.invalidateQueries({ queryKey: ['dict-items', activeCode] });

  const deleteTypeMutation = useMutation({
    mutationFn: deleteDictType,
    onSuccess: () => {
      message.success('字典已删除');
      setSelected(undefined);
      refreshTypes();
    },
    onError: (err: Error) => message.error(err.message || '删除失败'),
  });

  const deleteItemMutation = useMutation({
    mutationFn: deleteDictItem,
    onSuccess: () => {
      message.success('字典项已删除');
      refreshItems();
      refreshTypes();
    },
    onError: (err: Error) => message.error(err.message || '删除失败'),
  });

  const itemColumns: ColumnsType<DictItem> = [
    { title: '名称', dataIndex: 'label', width: 110 },
    {
      title: '值',
      dataIndex: 'value',
      width: 100,
      render: (value: string) => (
        <Text code style={{ fontSize: 12 }}>
          {value}
        </Text>
      ),
    },
    { title: '排序', dataIndex: 'sort', width: 60 },
    {
      title: '状态',
      dataIndex: 'status',
      width: 76,
      render: (value: string) =>
        value === 'enabled' ? (
          <Tag color="green">启用</Tag>
        ) : (
          <Tag>停用</Tag>
        ),
    },
    {
      title: '颜色',
      dataIndex: 'color',
      width: 70,
      render: (value: string) =>
        value ? <Tag color={value}>{value}</Tag> : '—',
    },
    {
      title: '更新时间',
      dataIndex: 'updated_at',
      width: 138,
      render: (value: string) => dayjs(value).format('YYYY-MM-DD HH:mm'),
    },
    {
      title: '操作',
      key: 'action',
      width: 150,
      render: (_, record) => (
        <Space size={0}>
          <Button
            type="link"
            size="small"
            icon={<EditOutlined />}
            onClick={() => setEditingItem(record)}
          >
            编辑
          </Button>
          <Button
            type="link"
            size="small"
            danger
            icon={<DeleteOutlined />}
            onClick={() =>
              modal.confirm({
                title: `删除字典项「${record.label}」？`,
                okText: '删除',
                okButtonProps: { danger: true },
                cancelText: '取消',
                onOk: () => deleteItemMutation.mutateAsync(record.id),
              })
            }
          >
            删除
          </Button>
        </Space>
      ),
    },
  ];

  return (
    <PageContainer
      header={{
        title: '数据字典',
        subTitle: '统一状态、类型等枚举，前端通过 /api/v1/dicts/:code 读取',
      }}
      extra={[
        <Button
          key="add"
          type="primary"
          icon={<PlusOutlined />}
          onClick={() => setCreatingType(true)}
        >
          新建字典
        </Button>,
      ]}
    >
      <Row gutter={16}>
        <Col xs={24} md={8} lg={7}>
          <Card
            variant="borderless"
            title="字典类型"
            extra={
              <Button
                type="text"
                size="small"
                icon={<ReloadOutlined />}
                onClick={() => typesQuery.refetch()}
              />
            }
          >
            <Input.Search
              allowClear
              placeholder="搜索编码或名称"
              onSearch={(value) => {
                setTypeKeyword(value.trim());
                setSelected(undefined);
                setKeyword('');
              }}
              style={{ marginBottom: 12 }}
            />
            <QueryState label="字典列表" query={typesQuery}>
              <List
                loading={typesQuery.isLoading}
                dataSource={types}
                locale={{ emptyText: <Empty description="还没有字典" /> }}
                renderItem={(item) => (
                  <List.Item
                    style={{
                      cursor: 'pointer',
                      padding: '10px 8px',
                      borderRadius: 8,
                      background:
                        item.code === activeCode
                          ? 'rgba(22,119,255,0.08)'
                          : undefined,
                    }}
                    onClick={() => {
                      setSelected(item.code);
                      setKeyword('');
                    }}
                    actions={[
                      <Button
                        key="edit"
                        type="text"
                        size="small"
                        icon={<EditOutlined />}
                        onClick={(event) => {
                          event.stopPropagation();
                          setEditingType(item);
                        }}
                      />,
                      <Button
                        key="delete"
                        type="text"
                        size="small"
                        danger
                        disabled={item.is_system}
                        icon={<DeleteOutlined />}
                        onClick={(event) => {
                          event.stopPropagation();
                          modal.confirm({
                            title: `删除字典「${item.name}」？`,
                            content: '字典下的字典项会一起删除。',
                            okText: '删除',
                            okButtonProps: { danger: true },
                            cancelText: '取消',
                            onOk: () =>
                              deleteTypeMutation.mutateAsync(item.id),
                          });
                        }}
                      />,
                    ]}
                  >
                    <List.Item.Meta
                      title={
                        <Space size={6}>
                          <span>{item.name}</span>
                          {item.is_system && <Tag color="gold">内置</Tag>}
                        </Space>
                      }
                      description={
                        <Text type="secondary" style={{ fontSize: 12 }}>
                          {item.code} · {item.item_count} 项
                        </Text>
                      }
                    />
                  </List.Item>
                )}
              />
            </QueryState>
          </Card>
        </Col>

        <Col xs={24} md={16} lg={17}>
          <Card
            variant="borderless"
            title={activeType ? `${activeType.name}（${activeType.code}）` : '字典项'}
            extra={
              <Space>
                <Input.Search
                  allowClear
                  key={activeCode}
                  disabled={!activeCode || typesQuery.isError}
                  placeholder="搜索名称或值"
                  style={{ width: 200 }}
                  onSearch={(value) => setKeyword(value.trim())}
                />
                <Button
                  type="primary"
                  icon={<PlusOutlined />}
                  disabled={!activeCode || typesQuery.isError}
                  onClick={() => setCreatingItem(true)}
                >
                  新增字典项
                </Button>
              </Space>
            }
          >
            {activeType?.remark && (
              <Text type="secondary">{activeType.remark}</Text>
            )}
            {!activeCode ? <Empty description="请先选择字典" /> : (
              <QueryState label="字典项" query={itemsQuery}>
                <Table<DictItem>
                  rowKey="id"
                  size="middle"
                  style={{ marginTop: activeType?.remark ? 12 : 0 }}
                  loading={itemsQuery.isLoading}
                  columns={itemColumns}
                  dataSource={itemsQuery.data?.list ?? []}
                  pagination={false}
                  scroll={{ x: 'max-content' }}
                  locale={{ emptyText: <Empty description="还没有字典项" /> }}
                />
              </QueryState>
            )}
          </Card>
        </Col>
      </Row>

      <ModalForm<{ code: string; name: string; remark?: string }>
        key={editingType?.id || 'create-type'}
        title={editingType ? '编辑字典' : '新建字典'}
        open={creatingType || Boolean(editingType)}
        initialValues={
          editingType
            ? { name: editingType.name, remark: editingType.remark }
            : undefined
        }
        modalProps={{ destroyOnClose: true }}
        onOpenChange={(open) => {
          if (!open) {
            setCreatingType(false);
            setEditingType(undefined);
          }
        }}
        onFinish={async (values) => {
          try {
            if (editingType) {
              await updateDictType(editingType.id, {
                name: values.name,
                remark: values.remark,
              });
              message.success('字典已更新');
            } else {
              await createDictType(values);
              message.success('字典已创建');
            }
            refreshTypes();
            return true;
          } catch (err) {
            message.error((err as Error).message || '保存失败');
            return false;
          }
        }}
      >
        {!editingType && (
          <ProFormText
            name="code"
            label="字典编码"
            placeholder="如 order_status，前端按它读取"
            rules={[
              { required: true, message: '请输入字典编码' },
              {
                pattern: /^[a-z][a-z0-9_.]{1,63}$/,
                message: '小写字母开头，仅含小写字母/数字/下划线/点',
              },
            ]}
          />
        )}
        <ProFormText
          name="name"
          label="字典名称"
          rules={[{ required: true, message: '请输入字典名称' }]}
        />
        <ProFormTextArea name="remark" label="备注" />
      </ModalForm>

      <ModalForm<DictItemPayload>
        key={editingItem?.id || 'create-item'}
        title={editingItem ? '编辑字典项' : '新增字典项'}
        open={creatingItem || Boolean(editingItem)}
        initialValues={
          editingItem ?? { status: 'enabled', sort: 0 }
        }
        modalProps={{ destroyOnClose: true }}
        onOpenChange={(open) => {
          if (!open) {
            setCreatingItem(false);
            setEditingItem(undefined);
          }
        }}
        onFinish={async (values) => {
          if (!activeCode) return false;
          try {
            if (editingItem) {
              await updateDictItem(editingItem.id, values);
              message.success('字典项已更新');
            } else {
              await createDictItem(activeCode, values);
              message.success('字典项已新增');
            }
            refreshItems();
            refreshTypes();
            return true;
          } catch (err) {
            message.error((err as Error).message || '保存失败');
            return false;
          }
        }}
      >
        <ProFormText
          name="label"
          label="名称"
          rules={[{ required: true, message: '请输入名称' }]}
        />
        <ProFormText
          name="value"
          label="值"
          extra="存库与接口返回的值，同一字典内唯一"
          rules={[{ required: true, message: '请输入值' }]}
        />
        <ProFormDigit name="sort" label="排序" min={0} />
        <ProFormSelect
          name="status"
          label="状态"
          options={[
            { label: '启用', value: 'enabled' },
            { label: '停用', value: 'disabled' },
          ]}
        />
        <ProFormText
          name="color"
          label="标签颜色"
          placeholder="antd 色名，如 green / gold / red"
        />
        <ProFormTextArea name="remark" label="备注" />
      </ModalForm>
    </PageContainer>
  );
};

export default Dictionaries;
