import { fileIo } from '@kit.CoreFileKit';
import { GlobalContext } from './GlobalContext';
import { AppLog } from './AppLog';

/**
 * 缓存目录统计与清理。业务侧把临时文件写进 context.cacheDir 即可被这里管理。
 */
export class FileCache {
  static async size(): Promise<number> {
    try {
      return await FileCache.directorySize(GlobalContext.getContext().cacheDir);
    } catch (error) {
      AppLog.warn(`统计缓存失败: ${JSON.stringify(error)}`);
      return 0;
    }
  }

  static async clear(): Promise<void> {
    const cacheDir = GlobalContext.getContext().cacheDir;
    try {
      const names = await fileIo.listFile(cacheDir);
      for (let i = 0; i < names.length; i++) {
        const path = `${cacheDir}/${names[i]}`;
        const stat = await fileIo.stat(path);
        if (stat.isDirectory()) {
          await fileIo.rmdir(path);
        } else {
          await fileIo.unlink(path);
        }
      }
    } catch (error) {
      AppLog.warn(`清理缓存失败: ${JSON.stringify(error)}`);
    }
  }

  private static async directorySize(path: string): Promise<number> {
    let total = 0;
    const names = await fileIo.listFile(path);
    for (let i = 0; i < names.length; i++) {
      const child = `${path}/${names[i]}`;
      const stat = await fileIo.stat(child);
      if (stat.isDirectory()) {
        total += await FileCache.directorySize(child);
      } else {
        total += stat.size;
      }
    }
    return total;
  }
}
