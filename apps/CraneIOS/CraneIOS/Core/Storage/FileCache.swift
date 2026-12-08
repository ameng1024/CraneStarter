//
//  FileCache.swift
//  CraneStarter
//

import Foundation
import OSLog

/// 简单的磁盘缓存：接口响应、图片或导出文件都可以按键存放。
/// 只负责读写与统计，不关心内容格式。
actor FileCache {
    private let directory: URL
    private let fileManager: FileManager

    init(directory: URL? = nil, fileManager: FileManager = .default) {
        self.fileManager = fileManager
        if let directory {
            self.directory = directory
        } else {
            let base = fileManager.urls(for: .cachesDirectory, in: .userDomainMask).first
                ?? URL.temporaryDirectory
            self.directory = base.appending(path: "CraneStarterCache", directoryHint: .isDirectory)
        }
        try? fileManager.createDirectory(at: self.directory, withIntermediateDirectories: true)
    }

    func data(for key: String) -> Data? {
        try? Data(contentsOf: fileURL(for: key))
    }

    func store(_ data: Data, for key: String) {
        do {
            try data.write(to: fileURL(for: key), options: .atomic)
        } catch {
            AppLog.storage.error("Cache write failed: \(error.localizedDescription, privacy: .public)")
        }
    }

    func remove(_ key: String) {
        try? fileManager.removeItem(at: fileURL(for: key))
    }

    func sizeInBytes() -> Int64 {
        guard let enumerator = fileManager.enumerator(
            at: directory,
            includingPropertiesForKeys: [.fileSizeKey],
            options: [.skipsHiddenFiles]
        ) else {
            return 0
        }
        var total: Int64 = 0
        for case let url as URL in enumerator {
            let size = (try? url.resourceValues(forKeys: [.fileSizeKey]).fileSize) ?? 0
            total += Int64(size)
        }
        return total
    }

    func clear() {
        guard let contents = try? fileManager.contentsOfDirectory(at: directory, includingPropertiesForKeys: nil) else {
            return
        }
        for url in contents {
            try? fileManager.removeItem(at: url)
        }
        AppLog.storage.info("Cache cleared")
    }

    private func fileURL(for key: String) -> URL {
        let safeName = key
            .replacingOccurrences(of: "/", with: "_")
            .replacingOccurrences(of: ":", with: "_")
        return directory.appending(path: safeName)
    }
}
