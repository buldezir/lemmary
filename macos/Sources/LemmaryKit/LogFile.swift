import Foundation

/// The server's log: its stdout and stderr appended to one file, with one
/// rotation, past `maxBytes` at a start, to `<name>.1`.
public enum LogFile {
    public static func handleForChildProcess(_ url: URL, maxBytes: Int = 20 << 20) -> FileHandle? {
        let size = (try? FileManager.default.attributesOfItem(atPath: url.path)[.size] as? Int) ?? 0
        if size > maxBytes {
            let old = url.appendingPathExtension("1")
            try? FileManager.default.removeItem(at: old)
            try? FileManager.default.moveItem(at: url, to: old)
        }
        try? FileManager.default.createDirectory(at: url.deletingLastPathComponent(), withIntermediateDirectories: true)
        if !FileManager.default.fileExists(atPath: url.path) {
            FileManager.default.createFile(atPath: url.path, contents: nil)
        }
        guard let handle = try? FileHandle(forWritingTo: url) else { return nil }
        _ = try? handle.seekToEnd()
        return handle
    }

    /// The end of what a log holds from `start` on, where a run began, for
    /// showing why its process died: whole lines, `bytes` of them at most.
    public static func tail(_ url: URL, from start: UInt64 = 0, bytes: Int = 4096) -> String {
        guard let handle = try? FileHandle(forReadingFrom: url) else { return "" }
        defer { try? handle.close() }
        let end = (try? handle.seekToEnd()) ?? 0
        let from = max(min(start, end), end > UInt64(bytes) ? end - UInt64(bytes) : 0)
        try? handle.seek(toOffset: from)
        let text = String(decoding: (try? handle.readToEnd()) ?? Data(), as: UTF8.self)
        guard from > start else { return text }
        guard let newline = text.firstIndex(of: "\n") else { return "" }
        return String(text[text.index(after: newline)...])
    }
}
