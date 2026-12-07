import type { SiteAssetType, SiteLinkType } from '@/services/crane/site';

export const POSITION_OPTIONS = [
  { label: '活动页', value: 'activity' },
  { label: '首页', value: 'home' },
  { label: '发现页', value: 'discover' },
  { label: '我的页面', value: 'profile' },
];

export const positionLabel = (value: string) =>
  POSITION_OPTIONS.find((item) => item.value === value)?.label || value;

export const TYPE_LABEL: Record<SiteAssetType, string> = {
  banner: 'Banner',
  ug: 'UG 通栏',
};

export const LINK_TYPE_LABEL: Record<SiteLinkType, string> = {
  none: '不跳转',
  url: '外部链接',
  app: 'APP 页面',
};
