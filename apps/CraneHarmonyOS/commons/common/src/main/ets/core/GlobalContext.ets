import { common } from '@kit.AbilityKit';

/**
 * UIAbilityContext 的全局入口，供 preferences / 文件 / 弹窗等基础能力使用。
 */
export class GlobalContext {
  private static context: common.UIAbilityContext | undefined = undefined;

  static init(context: common.UIAbilityContext): void {
    GlobalContext.context = context;
  }

  static getContext(): common.UIAbilityContext {
    if (GlobalContext.context === undefined) {
      throw new Error('GlobalContext 尚未初始化，请在 EntryAbility.onCreate 中调用 init');
    }
    return GlobalContext.context;
  }
}
