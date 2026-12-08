/**
 * 窗口宽度断点：XS / SM / MD / LG 四档。
 * 判断依据是应用当前窗口宽度（vp），不是设备型号；分屏、横竖屏和折叠屏都会在运行期间换挡。
 */
export enum BreakpointType {
  XS = 'XS',
  SM = 'SM',
  MD = 'MD',
  LG = 'LG'
}

/** 极窄窗口：小型浮动窗口、极窄分屏。 */
export const XS_UPPER_BOUND: number = 320;
/** Material 3 的 Medium 下限，和另外两端取同一组阈值。 */
export const SM_UPPER_BOUND: number = 600;
/** Material 3 的 Expanded 下限。 */
export const MD_UPPER_BOUND: number = 840;

export function resolveBreakpoint(widthVp: number): BreakpointType {
  if (widthVp < XS_UPPER_BOUND) {
    return BreakpointType.XS;
  }
  if (widthVp < SM_UPPER_BOUND) {
    return BreakpointType.SM;
  }
  if (widthVp < MD_UPPER_BOUND) {
    return BreakpointType.MD;
  }
  return BreakpointType.LG;
}

export interface BreakpointOptions<T> {
  xs?: T;
  sm?: T;
  md?: T;
  lg?: T;
}

function orderOf(type: BreakpointType): number {
  if (type === BreakpointType.XS) {
    return 0;
  }
  if (type === BreakpointType.SM) {
    return 1;
  }
  if (type === BreakpointType.MD) {
    return 2;
  }
  return 3;
}

/**
 * 断点取值：当前档有值就用当前档；没有就向更小档找，再向更大档找；最后用 defaultValue。
 * 全为空时直接抛错，避免页面静默拿到空值。
 */
export function resolveBreakpointValue<T>(
  type: BreakpointType,
  options: BreakpointOptions<T>,
  defaultValue?: T
): T {
  const ordered: (T | undefined)[] = [options.xs, options.sm, options.md, options.lg];
  const index: number = orderOf(type);

  const exact: T | undefined = ordered[index];
  if (exact !== undefined) {
    return exact;
  }
  for (let i: number = index - 1; i >= 0; i--) {
    const value: T | undefined = ordered[i];
    if (value !== undefined) {
      return value;
    }
  }
  for (let i: number = index + 1; i < ordered.length; i++) {
    const value: T | undefined = ordered[i];
    if (value !== undefined) {
      return value;
    }
  }
  if (defaultValue !== undefined) {
    return defaultValue;
  }
  for (let i: number = 0; i < ordered.length; i++) {
    const value: T | undefined = ordered[i];
    if (value !== undefined) {
      return value;
    }
  }
  throw new Error('断点取值不能全为空，请至少提供一个档位的值');
}

/** 按窗口宽度取值，用法：`bp(widthVp, { xs: 1, sm: 2, md: 3, lg: 4 })`。 */
export function bp<T>(widthVp: number, options: BreakpointOptions<T>, defaultValue?: T): T {
  return resolveBreakpointValue(resolveBreakpoint(widthVp), options, defaultValue);
}

/** 断点规则文案：三端用同一组阈值，直接由常量拼出来，避免写死后对不上。 */
export function breakpointRuleText(): string {
  return `XS < ${XS_UPPER_BOUND} · SM < ${SM_UPPER_BOUND} · MD < ${MD_UPPER_BOUND} · LG ≥ ${MD_UPPER_BOUND}`;
}
