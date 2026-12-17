import AppKit
import Darwin
import LemmaryKit
import Observation
import ServiceManagement

enum Paths {
    static let identity = AppIdentity(bundleID: Bundle.main.bundleIdentifier)
    static let appSupport = URL.applicationSupportDirectory.appending(path: identity.name, directoryHint: .isDirectory)
    static let data = appSupport.appending(path: "pb_data", directoryHint: .isDirectory)
    static let localAI = appSupport.appending(path: "local_ai", directoryHint: .isDirectory)
    static let pidFile = appSupport.appending(path: "lemmary.pid")
    static let envFile = appSupport.appending(path: ".env")
    /// In the home folder rather than Documents, which macOS asks before
    /// letting the server read.
    static let defaultImportDir = URL.homeDirectory.appending(path: identity.importFolderName, directoryHint: .isDirectory)
    static let logs = URL.libraryDirectory.appending(path: "Logs/\(identity.name)", directoryHint: .isDirectory)
    static let log = logs.appending(path: "lemmary.log")
    static let server = Bundle.main.executableURL!.deletingLastPathComponent().appending(path: "lemmary-server")
    static let publicDir = Bundle.main.resourceURL!.appending(path: "public", directoryHint: .isDirectory)
}

enum Preferences {
    static var port: Int {
        let port = UserDefaults.standard.integer(forKey: "Port")
        return port > 0 ? port : Paths.identity.defaultPort
    }
}

enum ServerStatus: Equatable {
    case stopped
    case starting
    case ready
    case failed(String)

    var label: String {
        switch self {
        case .stopped: String(localized: "Stopped")
        case .starting: String(localized: "Starting…")
        case .ready: String(localized: "Running")
        case .failed(let why): why
        }
    }

    var color: NSColor {
        switch self {
        case .ready: .systemGreen
        case .starting: .systemOrange
        case .failed: .systemRed
        case .stopped: .secondaryLabelColor
        }
    }
}

/// Runs the bundled `lemmary-server serve` and keeps it running: restarted after a
/// crash with a growing pause, stopped gracefully on quit so it can stop the
/// Engine's llama-server in turn.
@MainActor @Observable
final class Server {
    private(set) var status = ServerStatus.stopped
    var lan = UserDefaults.standard.bool(forKey: "LAN") {
        didSet {
            UserDefaults.standard.set(lan, forKey: "LAN")
            restart()
        }
    }
    var importDir = UserDefaults.standard.string(forKey: "ImportFolder").map { URL(filePath: $0, directoryHint: .isDirectory) }
        ?? Paths.defaultImportDir {
        didSet {
            UserDefaults.standard.set(importDir.path, forKey: "ImportFolder")
            restart()
        }
    }

    var launch: ServerLaunch {
        let info = Bundle.main.infoDictionary ?? [:]
        return ServerLaunch(
            port: Preferences.port, lan: lan,
            dataDir: Paths.data, localAIDir: Paths.localAI, publicDir: Paths.publicDir, importDir: importDir,
            version: info["CFBundleShortVersionString"] as? String,
            revision: info["LemmaryRevision"] as? String
        )
    }

    private var process: Process?
    private var startedAt = ContinuousClock.now
    /// Where this run's lines begin in the log, which earlier runs share.
    private var logStart: UInt64 = 0
    private var backoff = Backoff()
    private var stopping = false
    private var restartWhenStopped = false
    private var restartTask: Task<Void, Never>?
    private var healthTask: Task<Void, Never>?
    private var openWhenReady = !UserDefaults.standard.bool(forKey: "Opened")

    func start() {
        guard process == nil else { return }
        restartTask?.cancel()
        stopping = false
        let launch = launch
        Self.reapStale(launch)

        try? FileManager.default.createDirectory(at: Paths.appSupport, withIntermediateDirectories: true)
        if !FileManager.default.fileExists(atPath: Paths.envFile.path) {
            try? EnvFile.defaults.write(to: Paths.envFile, atomically: true, encoding: .utf8)
        }
        // A folder someone chose is theirs: one that is missing may be on a
        // disk that is not mounted yet, and is left for them to bring back.
        if importDir == Paths.defaultImportDir {
            try? FileManager.default.createDirectory(at: importDir, withIntermediateDirectories: true)
        }
        let output = LogFile.handleForChildProcess(Paths.log)
        logStart = (try? output?.offset()) ?? 0
        let process = Process()
        process.executableURL = Paths.server
        process.arguments = launch.arguments
        process.environment = launch.environment(
            inheriting: ProcessInfo.processInfo.environment,
            envFile: (try? String(contentsOf: Paths.envFile, encoding: .utf8)) ?? ""
        )
        // Where the server looks for an optional .env.
        process.currentDirectoryURL = Paths.appSupport
        process.standardOutput = output ?? FileHandle.nullDevice
        process.standardError = output ?? FileHandle.nullDevice
        process.standardInput = FileHandle.nullDevice
        process.terminationHandler = { [weak self] finished in
            let code = finished.terminationStatus
            Task { @MainActor in self?.exited(code) }
        }
        do {
            try process.run()
        } catch {
            status = .failed(String(localized: "Could not start the server: \(error.localizedDescription)"))
            return
        }
        try? output?.close()
        self.process = process
        startedAt = .now
        try? String(process.processIdentifier).write(to: Paths.pidFile, atomically: true, encoding: .utf8)
        status = .starting
        watchHealth(launch)
    }

    func restart() {
        if process == nil {
            start()
        } else {
            restartWhenStopped = true
            stop()
        }
    }

    func stop() {
        stopping = true
        restartTask?.cancel()
        healthTask?.cancel()
        process?.terminate()
        if process == nil { status = .stopped }
    }

    /// For quitting: the termination handler cannot run while the main thread
    /// waits here, so the process is reaped directly. The server needs a few
    /// seconds to finish requests and stop llama-server.
    func stopAndWait() {
        guard let process else { return }
        stopping = true
        restartTask?.cancel()
        healthTask?.cancel()
        process.terminate()
        let deadline = ContinuousClock.now + .seconds(10)
        while process.isRunning && ContinuousClock.now < deadline {
            usleep(50_000)
        }
        if process.isRunning {
            kill(process.processIdentifier, SIGKILL)
            Self.reapEngine(launch)
        }
        try? FileManager.default.removeItem(at: Paths.pidFile)
    }

    /// Files already in the folder are imported too, once each.
    func chooseImportFolder() {
        let panel = NSOpenPanel()
        panel.canChooseDirectories = true
        panel.canChooseFiles = false
        panel.canCreateDirectories = true
        panel.directoryURL = importDir
        panel.message = String(localized: "Choose the folder whose files Lemmary imports.")
        panel.prompt = String(localized: "Choose")
        NSApp.activate()
        if panel.runModal() == .OK, let url = panel.url, url != importDir {
            importDir = url
        }
    }

    func open() {
        let launch = launch
        guard servesPort(launch) else { return }
        Task { NSWorkspace.shared.open(await Account.signedInURL(launch)) }
    }

    /// Whether what answers on the port is this run's server. Something else
    /// may have taken the port first, another user's process for one, and the
    /// admin's password must not be sent to it.
    private func servesPort(_ launch: ServerLaunch) -> Bool {
        guard let process, process.isRunning else { return false }
        return Processes.listens(process.processIdentifier, onTCPPort: launch.port)
    }

    private func exited(_ code: Int32) {
        process = nil
        healthTask?.cancel()
        try? FileManager.default.removeItem(at: Paths.pidFile)
        if restartWhenStopped {
            restartWhenStopped = false
            start()
            return
        }
        if stopping {
            status = .stopped
            return
        }
        if ContinuousClock.now - startedAt > .seconds(60) { backoff.reset() }
        let reason = ServerLog.lastError(in: LogFile.tail(Paths.log, from: logStart)) ?? String(localized: "The server stopped (status \(Int(code)))")
        let delay = backoff.next()
        status = .failed(String(localized: "\(reason) — retrying in \(Int(delay)) s"))
        restartTask = Task { [weak self] in
            try? await Task.sleep(for: .seconds(delay))
            guard !Task.isCancelled else { return }
            self?.start()
        }
    }

    private func watchHealth(_ launch: ServerLaunch) {
        healthTask?.cancel()
        healthTask = Task { [weak self] in
            var failures = 0
            while !Task.isCancelled {
                var request = URLRequest(url: launch.api("/api/health"))
                request.timeoutInterval = 3
                let code = (try? await URLSession.shared.data(for: request)).flatMap { ($0.1 as? HTTPURLResponse)?.statusCode }
                guard let self, !Task.isCancelled else { return }
                if code == 200, servesPort(launch) {
                    failures = 0
                    if status != .ready {
                        await Account.ensure(launch)
                        guard !Task.isCancelled else { return }
                    }
                    status = .ready
                    if openWhenReady {
                        openWhenReady = false
                        UserDefaults.standard.set(true, forKey: "Opened")
                        open()
                    }
                } else if status == .ready {
                    failures += 1
                    if failures >= 3 { status = .failed(String(localized: "Not answering")) }
                }
                try? await Task.sleep(for: status == .ready ? .seconds(10) : .seconds(1))
            }
        }
    }

    /// A server left behind by a run that did not quit cleanly (a crash, a
    /// force quit) still holds the port. It is stopped only if the pid file
    /// names a process that really is the `lemmary-server` of a copy of this
    /// app: not what the pid has gone to since, and not the server of a build
    /// with another bundle ID, which has data of its own.
    private static func reapStale(_ launch: ServerLaunch) {
        defer {
            try? FileManager.default.removeItem(at: Paths.pidFile)
            reapEngine(launch)
        }
        guard let text = try? String(contentsOf: Paths.pidFile, encoding: .utf8),
              let pid = pid_t(text.trimmingCharacters(in: .whitespacesAndNewlines)), pid > 0,
              isOwnServer(pid) else { return }
        kill(pid, SIGTERM)
        for _ in 0..<200 where isOwnServer(pid) {
            usleep(50_000)
        }
        if isOwnServer(pid) { kill(pid, SIGKILL) }
    }

    /// Whether `pid` is, at this moment, the server of a copy of this app.
    /// Asked before every signal: a stale server is nobody's child here, so
    /// the pid of one that has exited may be another process's already.
    private static func isOwnServer(_ pid: pid_t) -> Bool {
        Processes.path(of: pid).map(Paths.identity.ownsServer) ?? false
    }

    /// llama-server has a process group of its own, so it outlives a server
    /// that crashed or was killed, with nothing left to stop it: outside a
    /// container no init does. Called while no server of this copy runs.
    private static func reapEngine(_ launch: ServerLaunch) {
        for pid in Processes.all() where Processes.path(of: pid).map(launch.ownsEngine) ?? false {
            kill(pid, SIGKILL)
        }
    }
}

private func string(_ buffer: [CChar]) -> String {
    String(decoding: buffer.prefix { $0 != 0 }.map { UInt8(bitPattern: $0) }, as: UTF8.self)
}

enum LoginItem {
    static var isEnabled: Bool { SMAppService.mainApp.status == .enabled }

    static func set(_ enabled: Bool) {
        do {
            if enabled {
                try SMAppService.mainApp.register()
            } else {
                try SMAppService.mainApp.unregister()
            }
        } catch {
            NSLog("Lemmary: login item: \(error.localizedDescription)")
        }
    }
}

enum HostInfo {
    /// The address other devices on the network open: the first IPv4 address
    /// on an interface that is up, preferring en0.
    static func lanIPv4() -> String? {
        var head: UnsafeMutablePointer<ifaddrs>?
        guard getifaddrs(&head) == 0, let first = head else { return nil }
        defer { freeifaddrs(head) }

        var found: [(name: String, address: String)] = []
        for pointer in sequence(first: first, next: { $0.pointee.ifa_next }) {
            let entry = pointer.pointee
            let flags = Int32(entry.ifa_flags)
            guard let addr = entry.ifa_addr, addr.pointee.sa_family == UInt8(AF_INET),
                  flags & IFF_UP != 0, flags & IFF_RUNNING != 0, flags & IFF_LOOPBACK == 0 else { continue }
            var host = [CChar](repeating: 0, count: Int(NI_MAXHOST))
            guard getnameinfo(addr, socklen_t(addr.pointee.sa_len), &host, socklen_t(host.count), nil, 0, NI_NUMERICHOST) == 0 else { continue }
            let address = string(host)
            if address.hasPrefix("169.254.") { continue }
            found.append((String(cString: entry.ifa_name), address))
        }
        return (found.first { $0.name == "en0" } ?? found.first { $0.name.hasPrefix("en") } ?? found.first)?.address
    }
}
