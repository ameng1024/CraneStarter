// @ts-ignore
/* eslint-disable */
import { request } from '@umijs/max';
import {
  getProfile,
  login as loginRequest,
  logout as logoutRequest,
} from '@/services/crane/account';
import { getMyPermissions } from '@/services/crane/rbac';
import { ApiError, clearToken } from '@/services/crane/http';

/** 后端资料 -> 布局层使用的 CurrentUser */
function toCurrentUser(profile: Awaited<ReturnType<typeof getProfile>>): API.CurrentUser {
  return {
    username: profile.username,
    name: profile.nickname || profile.username,
    avatar: profile.avatar,
    userid: profile.id,
    email: profile.email,
    signature: profile.signature,
    title: profile.title,
    group: profile.team,
    tags: profile.tags,
    country: 'China',
    geographic: {
      province: { label: profile.province, key: profile.province },
      city: { label: profile.city, key: profile.city },
    },
    address: profile.address,
    phone: profile.phone,
    role: profile.role,
    // 除 C 端普通用户外，所有角色都能进后台；具体能看什么由 permissions 决定
    access: profile.role === 'user' ? 'user' : 'admin',
  };
}

/** 获取当前的用户 GET /api/v1/account/profile */
export async function currentUser(options?: { [key: string]: any }) {
  const profile = await getProfile();
  const current = toCurrentUser(profile);
  try {
    const permissionInfo = await getMyPermissions();
    current.permissions = permissionInfo.permissions;
    current.isSuper = permissionInfo.is_super;
  } catch {
    current.permissions = [];
    current.isSuper = false;
  }
  return { data: current, success: true, ...(options || {}) };
}

/** 退出登录接口 POST /api/v1/auth/logout */
export async function outLogin(options?: { [key: string]: any }) {
  try {
    await logoutRequest();
  } finally {
    clearToken();
  }
  return { data: {}, success: true, ...(options || {}) };
}

/** 登录接口 POST /api/v1/auth/login（账户密码 / 手机验证码） */
export async function login(body: API.LoginParams, options?: { [key: string]: any }) {
  const type = body.type === 'mobile' ? 'mobile' : 'account';
  try {
    const result = await loginRequest({
      type,
      username: body.username,
      password: body.password,
      phone: body.phone,
      code: body.captcha,
    });
    return {
      status: 'ok',
      type,
      currentAuthority: result.role === 'user' ? 'user' : 'admin',
      ...(options || {}),
    } as API.LoginResult;
  } catch (error) {
    if (error instanceof ApiError) {
      return {
        status: 'error',
        type,
        currentAuthority: 'guest',
        errorMessage: error.message,
      } as API.LoginResult;
    }
    throw error;
  }
}

/** 此处后端没有提供注释 GET /api/notices */
export async function getNotices(options?: { [key: string]: any }) {
  return request<API.NoticeIconList>('/api/notices', {
    method: 'GET',
    ...(options || {}),
  });
}

/** 获取规则列表 GET /api/rule */
export async function rule(
  params: {
    // query
    /** 当前的页码 */
    current?: number;
    /** 页面的容量 */
    pageSize?: number;
  },
  options?: { [key: string]: any },
) {
  return request<API.RuleList>('/api/rule', {
    method: 'GET',
    params: {
      ...params,
    },
    ...(options || {}),
  });
}

/** 更新规则 PUT /api/rule */
export async function updateRule(options?: { [key: string]: any }) {
  return request<API.RuleListItem>('/api/rule', {
    method: 'POST',
    data: {
      method: 'update',
      ...(options || {}),
    },
  });
}

/** 新建规则 POST /api/rule */
export async function addRule(options?: { [key: string]: any }) {
  return request<API.RuleListItem>('/api/rule', {
    method: 'POST',
    data: {
      method: 'post',
      ...(options || {}),
    },
  });
}

/** 删除规则 DELETE /api/rule */
export async function removeRule(options?: { [key: string]: any }) {
  return request<Record<string, any>>('/api/rule', {
    method: 'POST',
    data: {
      method: 'delete',
      ...(options || {}),
    },
  });
}
