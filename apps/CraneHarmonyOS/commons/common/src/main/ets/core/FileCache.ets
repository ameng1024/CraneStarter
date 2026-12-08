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

  /** 写入一个缓存文本文件，返回写入后的字节数。 */
  static async writeText(name: string, text: string): Promise<number> {
    const path = `${GlobalContext.getContext().cacheDir}/${name}`;
    try {
      const file = fileIo.openSync(path, fileIo.OpenMode.CREATE | fileIo.OpenMode.READ_WRITE | fileIo.OpenMode.TRUNC);
      fileIo.writeSync(file.fd, text);
      fileIo.closeSync(file);
      const stat = await fileIo.stat(path);
      return stat.size;
    } catch (error) {
      AppLog.warn(`写入缓存失败: ${JSON.stringify(error)}`);
      return 0;
    }
  }

  /** 读回缓存文本，文件不存在时返回 undefined。 */
  static async readText(name: string): Promise<string | undefined> {
    const path = `${GlobalContext.getContext().cacheDir}/${name}`;
    try {
      const exists = await fileIo.access(path);
      if (!exists) {
        return undefined;
      }
      return fileIo.readTextSync(path);
    } catch (error) {
      AppLog.warn(`读取缓存失败: ${JSON.stringify(error)}`);
      return undefined;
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
