import type { ListItemDataType } from './data.d';

const titles = [
  'Alipay',
  'Angular',
  'Ant Design',
  'Ant Design Pro',
  'Bootstrap',
  'React',
  'Vue',
  'Webpack',
];

const avatars = [
  'https://gw.alipayobjects.com/zos/rmsportal/WdGqmHpayyMjiEhcKoVE.png',
  'https://gw.alipayobjects.com/zos/rmsportal/zOsKZmFRdUtvpqCImOVY.png',
  'https://gw.alipayobjects.com/zos/rmsportal/dURIMkkrRFpPgTuzkwnB.png',
  'https://gw.alipayobjects.com/zos/rmsportal/sfjbOqnsXXJgNCjCzDBL.png',
  'https://gw.alipayobjects.com/zos/rmsportal/siCrBXXhmvTQGWPNLBow.png',
  'https://gw.alipayobjects.com/zos/rmsportal/kZzEzemZyKLKFsojXItE.png',
  'https://gw.alipayobjects.com/zos/rmsportal/ComBAopevLwENQdKWiIn.png',
  'https://gw.alipayobjects.com/zos/rmsportal/nxkuOJlFJuAUhzlMTCEe.png',
];

const covers = [
  'https://gw.alipayobjects.com/zos/rmsportal/uMfMFlvUuceEyPpotzlq.png',
  'https://gw.alipayobjects.com/zos/rmsportal/iZBVOIhGJiAnhplqjvZW.png',
  'https://gw.alipayobjects.com/zos/rmsportal/iXjVmWVHbCJAyqvDxdtx.png',
  'https://gw.alipayobjects.com/zos/rmsportal/gLaIAoVWTtLbBWZNYEMg.png',
];

const owners = [
  '付小小',
  '曲丽丽',
  '林东东',
  '周星星',
  '吴加好',
  '朱偏右',
  '鱼酱',
  '乐哥',
];

const descriptions = [
  '那是一种内在的东西，他们到达不了，也无法触及的',
  '希望是一个好东西，也许是最好的，好东西是不会消亡的',
  '生命就像一盒巧克力，结果往往出人意料',
  '城镇中有那么多的酒馆，她却偏偏走进了我的酒馆',
  '那时候我只会想自己想要什么，从不想自己拥有什么',
];

const members = [
  {
    avatar:
      'https://gw.alipayobjects.com/zos/rmsportal/ZiESqWwCXBRQoaPONSJe.png',
    name: '曲丽丽',
    id: 'member1',
  },
  {
    avatar:
      'https://gw.alipayobjects.com/zos/rmsportal/tBOxZPlITHqwlGjsJWaF.png',
    name: '王昭君',
    id: 'member2',
  },
  {
    avatar:
      'https://gw.alipayobjects.com/zos/rmsportal/sBxjgqiuHMGRkIjqlQCd.png',
    name: '董娜娜',
    id: 'member3',
  },
];

const HOUR = 1000 * 60 * 60;

/**
 * 个人中心「文章 / 应用 / 项目」演示数据。
 * 这部分沿用模板预置内容，与后端无关，可后续替换成真实业务数据。
 */
function createDemoList(kind: string, count: number): ListItemDataType[] {
  return Array.from({ length: count }).map((_, index) => {
    const updatedAt = new Date(Date.now() - HOUR * 2 * index).getTime();
    return {
      id: `${kind}-${index + 1}`,
      owner: owners[index % owners.length],
      title: titles[index % titles.length],
      avatar: avatars[index % avatars.length],
      cover:
        Math.floor(index / 4) % 2 === 0
          ? covers[index % covers.length]
          : covers[3 - (index % covers.length)],
      status: (['active', 'exception', 'normal'] as const)[index % 3],
      percent: 60 + ((index * 7) % 40),
      logo: avatars[index % avatars.length],
      href: 'https://ant.design',
      updatedAt,
      createdAt: updatedAt,
      subDescription: descriptions[index % descriptions.length],
      description:
        '在中台产品的研发过程中，会出现不同的设计规范和实现方式，但其中往往存在很多类似的页面和组件，这些类似的组件会被抽离成一套标准规范。',
      activeUser: 100000 + index * 137,
      newUser: 1000 + index * 13,
      star: 100 + index * 3,
      like: 100 + index * 5,
      message: 10 + index,
      content:
        '段落示意：蚂蚁集团设计平台 ant.design，用最小的工作量，无缝接入蚂蚁集团生态，提供跨越设计与开发的体验解决方案。',
      members,
    };
  });
}

export const articleList = createDemoList('article', 8);
export const applicationList = createDemoList('application', 8);
export const projectList = createDemoList('project', 8);

export const demoTotal = {
  articles: articleList.length,
  applications: applicationList.length,
  projects: projectList.length,
};
