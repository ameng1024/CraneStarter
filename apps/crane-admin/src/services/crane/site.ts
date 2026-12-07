import { api } from './http';

export type SiteAssetType = 'banner' | 'ug';
export type SiteAssetStatus = 'enabled' | 'disabled';
export type SiteLinkType = 'none' | 'url' | 'app';

export type SiteAsset = {
  id: string;
  position: string;
  type: SiteAssetType;
  title: string;
  description: string;
  image: string;
  images: string[];
  link_type: SiteLinkType;
  link: string;
  sort: number;
  status: SiteAssetStatus;
  created_at: string;
  updated_at: string;
};

export type SiteAssetListResult = {
  page: number;
  page_size: number;
  total: number;
  banner_count: number;
  ug_count: number;
  list: SiteAsset[];
};

export type SiteAssetPayload = {
  position: string;
  type: SiteAssetType;
  title: string;
  description?: string;
  image?: string;
  images: string[];
  link_type: SiteLinkType;
  link?: string;
  sort?: number;
  status?: SiteAssetStatus;
};

export type SitePlacement = {
  position: string;
  banner: SiteAsset[];
  ug: SiteAsset[];
};

export const listSiteAssets = ({
  position = 'activity',
  type,
  keyword,
  status,
  page = 1,
  pageSize = 100,
}: {
  position?: string;
  type?: SiteAssetType;
  keyword?: string;
  status?: SiteAssetStatus;
  page?: number;
  pageSize?: number;
}) =>
  api<SiteAssetListResult>('/api/v1/site/assets', {
    method: 'GET',
    params: {
      position,
      page,
      page_size: pageSize,
      ...(type ? { type } : {}),
      ...(keyword ? { keyword } : {}),
      ...(status ? { status } : {}),
    },
  });

export const createSiteAsset = (payload: SiteAssetPayload) =>
  api<SiteAsset>('/api/v1/site/assets', {
    method: 'POST',
    data: payload,
  });

export const updateSiteAsset = (
  id: string,
  payload: Partial<SiteAssetPayload>,
) =>
  api<SiteAsset>(`/api/v1/site/assets/${id}`, {
    method: 'PUT',
    data: payload,
  });

export const deleteSiteAsset = (id: string) =>
  api<null>(`/api/v1/site/assets/${id}`, {
    method: 'DELETE',
  });

export const getSitePlacement = (position: string) =>
  api<SitePlacement>(`/api/v1/site/placements/${position}`, {
    method: 'GET',
  });
