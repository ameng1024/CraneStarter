/**
 * @see https://umijs.org/docs/max/access#access
 * 权限点与后端 service.PermissionCatalog 对齐：有 read 就能看到菜单，写操作由后端再校验一次。
 * */
export default function access(
  initialState: { currentUser?: API.CurrentUser } | undefined,
) {
  const { currentUser } = initialState ?? {};
  const permissions = currentUser?.permissions ?? [];
  const isSuper = Boolean(currentUser?.isSuper);
  const can = (permission: string) =>
    Boolean(currentUser) && (isSuper || permissions.includes(permission));

  return {
    canAdmin: currentUser && currentUser.access === 'admin',
    canDashboard: can('dashboard.read'),
    canUsers: can('system.users.read'),
    canRoles: can('system.roles.read'),
    canAudit: can('system.audit.read'),
    canDict: can('system.dict.read'),
    canMedia: can('system.media.read'),
    canSettings: can('system.settings.read'),
    canContent: can('content.read'),
    canMembership: can('membership.read'),
    canRefund: can('refund.read'),
    canReconcile: can('reconcile.read'),
    canPoints: can('points.read'),
    canPresence: can('presence.read'),
    canMessages: can('messages.read'),
    canAi: can('ai.write'),
    canFeedback: can('system.settings.read'),
    // 菜单分组：任一子项有权限，分组就显示
    canUserOps:
      can('system.users.read') ||
      can('presence.read') ||
      can('messages.read') ||
      can('system.settings.read'),
    canMembershipGroup:
      can('membership.read') ||
      can('refund.read') ||
      can('reconcile.read') ||
      can('points.read'),
    canContentCenter: can('content.read') || can('system.media.read'),
    canSystem:
      can('system.roles.read') ||
      can('system.audit.read') ||
      can('system.dict.read') ||
      can('system.settings.read'),
  };
}
