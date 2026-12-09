import {
  ApiOutlined,
  AppstoreOutlined,
  BarChartOutlined,
  CheckCircleOutlined,
  FormOutlined,
  IdcardOutlined,
  ProfileOutlined,
  TableOutlined,
  UserOutlined,
  WarningOutlined,
} from '@ant-design/icons';
import { PageContainer } from '@ant-design/pro-components';
import { Card, Col, Row, Tag, Typography } from 'antd';
import type { ReactNode } from 'react';
import { Link } from 'umi';

const { Paragraph, Text } = Typography;

type DemoItem = { label: string; path: string };
type DemoGroup = {
  title: string;
  icon: ReactNode;
  desc: string;
  items: DemoItem[];
};

// 模板示例都来自脚手架自带页面，业务上用不到时不用删，留在这里当参考即可
const GROUPS: DemoGroup[] = [
  {
    title: 'Dashboard',
    icon: <BarChartOutlined />,
    desc: '分析页 / 监控页 / 工作台三套看板布局。',
    items: [
      { label: '分析页', path: '/dashboard/analysis' },
      { label: '监控页', path: '/dashboard/monitor' },
      { label: '工作台', path: '/dashboard/workplace' },
    ],
  },
  {
    title: '表单页',
    icon: <FormOutlined />,
    desc: '基础表单、分步表单、高级表单。',
    items: [
      { label: '基础表单', path: '/form/basic-form' },
      { label: '分步表单', path: '/form/step-form' },
      { label: '高级表单', path: '/form/advanced-form' },
    ],
  },
  {
    title: '列表页',
    icon: <TableOutlined />,
    desc: '查询表格、标准列表、卡片列表、搜索列表。',
    items: [
      { label: '查询表格', path: '/list/table-list' },
      { label: '标准列表', path: '/list/basic-list' },
      { label: '卡片列表', path: '/list/card-list' },
      { label: '搜索列表', path: '/list/search' },
    ],
  },
  {
    title: '详情页',
    icon: <ProfileOutlined />,
    desc: '基础详情与高级详情的排版参考。',
    items: [
      { label: '基础详情', path: '/profile/basic' },
      { label: '高级详情', path: '/profile/advanced' },
    ],
  },
  {
    title: '结果页',
    icon: <CheckCircleOutlined />,
    desc: '成功、失败两种结果反馈。',
    items: [
      { label: '成功页', path: '/result/success' },
      { label: '失败页', path: '/result/fail' },
    ],
  },
  {
    title: '异常页',
    icon: <WarningOutlined />,
    desc: '403 / 404 / 500 三种异常状态。',
    items: [
      { label: '403', path: '/exception/403' },
      { label: '404', path: '/exception/404' },
      { label: '500', path: '/exception/500' },
    ],
  },
  {
    title: '个人页',
    icon: <UserOutlined />,
    desc: '个人中心与个人设置（右上角头像也会进这里）。',
    items: [
      { label: '个人中心', path: '/account/center' },
      { label: '个人设置', path: '/account/settings' },
    ],
  },
  {
    title: '管理页',
    icon: <AppstoreOutlined />,
    desc: '后台二级页面的典型结构。',
    items: [{ label: '二级管理页', path: '/admin/sub-page' }],
  },
];

const TemplatesPage: React.FC = () => (
  <PageContainer
    header={{
      title: '模板示例',
      subTitle: '脚手架自带页面，留作参考，日常业务不用管',
    }}
  >
    <Card>
      <Paragraph type="secondary">
        这些页面是模板自带的示例，已经从侧栏收进这里，避免和真实业务菜单混在一起。需要抄布局时点进去看即可，
        也可以直接复制对应源码。
      </Paragraph>
      <Row gutter={[16, 16]}>
        {GROUPS.map((group) => (
          <Col key={group.title} xs={24} sm={12} xl={8} xxl={6}>
            <Card
              size="small"
              style={{ height: '100%' }}
              title={
                <Text strong>
                  {group.icon} {group.title}
                </Text>
              }
            >
              <Paragraph type="secondary" style={{ minHeight: 44 }}>
                {group.desc}
              </Paragraph>
              <div style={{ display: 'flex', flexWrap: 'wrap', gap: 8 }}>
                {group.items.map((item) => (
                  <Link key={item.path} to={item.path}>
                    <Tag icon={<ApiOutlined />}>{item.label}</Tag>
                  </Link>
                ))}
              </div>
            </Card>
          </Col>
        ))}
      </Row>
    </Card>
  </PageContainer>
);

export default TemplatesPage;
