import Foundation
import LemmaryKit
import Testing

struct ServerLaunchTests {
    let launch = ServerLaunch(
        port: 8095, lan: false,
        dataDir: URL(filePath: "/Users/a/Library/Application Support/Lemmary/pb_data"),
        localAIDir: URL(filePath: "/Users/a/Library/Application Support/Lemmary/local_ai"),
        publicDir: URL(filePath: "/Applications/Lemmary.app/Contents/Resources/public"),
        importDir: URL(filePath: "/Users/a/Scans"),
        version: "2026.12.14", revision: "abc123"
    )

    @Test func commandLineServesOnLoopbackByDefault() {
        #expect(launch.arguments == [
            "serve",
            "--http=127.0.0.1:8095",
            "--dir=/Users/a/Library/Application Support/Lemmary/pb_data",
            "--publicDir=/Applications/Lemmary.app/Contents/Resources/public",
        ])
        #expect(launch.url.absoluteString == "http://localhost:8095")
    }

    @Test func lanListensOnEveryInterface() {
        var lan = launch
        lan.lan = true
        #expect(lan.arguments[1] == "--http=0.0.0.0:8095")
    }

    @Test func environmentKeepsTheAppsAndTurnsTheImageCheckOff() {
        let env = launch.environment(inheriting: ["HOME": "/Users/a", "LOG_LEVEL": "debug", "UPDATE_CHECK_ENABLED": "1"])
        #expect(env["HOME"] == "/Users/a")
        #expect(env["LOG_LEVEL"] == "debug")
        #expect(env["UPDATE_CHECK_ENABLED"] == "0")
        #expect(env["LOCAL_AI_DIR"] == "/Users/a/Library/Application Support/Lemmary/local_ai")
        #expect(env["LEMMARY_VERSION"] == "v2026.12.14")
        #expect(env["LEMMARY_REVISION"] == "abc123")
        #expect(env["OMP_NUM_THREADS"] == "1")
        #expect(env["LOCAL_AI_IDLE_MINUTES"] == "5")
        #expect(env["INGEST_DIR"] == "/Users/a/Scans")
    }

    @Test func localBuildHasNoVersion() {
        var local = launch
        local.version = "0.1"
        local.revision = nil
        local.importDir = nil
        let env = local.environment(inheriting: [:])
        #expect(env["LEMMARY_VERSION"] == nil)
        #expect(env["INGEST_DIR"] == nil)
        #expect(env["LOG_LEVEL"] == "info")
    }

    @Test func backoffDoublesUpToAMinute() {
        var backoff = Backoff()
        #expect((0..<8).map { _ in backoff.next() } == [1, 2, 4, 8, 16, 32, 60, 60])
        backoff.reset()
        #expect(backoff.next() == 1)
    }

    @Test func lastErrorReadsSlogJSONAndPlainLines() {
        let json = #"""
        {"level":"INFO","msg":"started"}
        {"level":"ERROR","msg":"migrations failed","error":"disk full"}
        {"level":"INFO","msg":"scan finished","errors":0}
        {"level":"WARN","msg":"mailbox","error":"timeout"}
        """#
        #expect(ServerLog.lastError(in: json) == "migrations failed: disk full")
        let plain = "2026/12/14 00:45:20 INFO ready\nError: listen tcp 127.0.0.1:8095: bind: address already in use\n"
        #expect(ServerLog.lastError(in: plain) == "Error: listen tcp 127.0.0.1:8095: bind: address already in use")
        #expect(ServerLog.lastError(in: "2026/12/14 00:45:20 boot: no key\n") == "2026/12/14 00:45:20 boot: no key")
        #expect(ServerLog.lastError(in: "all fine\n") == nil)
        #expect(ServerLog.lastError(in: #"{"level":"INFO","msg":"no error here","errors":0}"# + "\n0 errors\n") == nil)
    }

    @Test func handoffIsOffOnceOtherDevicesAreLetInUnlessTheEnvFileDecides() {
        var lan = launch
        lan.lan = true
        #expect(launch.environment(inheriting: [:])["AUTH_HANDOFF_ENABLED"] == "1")
        #expect(lan.environment(inheriting: [:])["AUTH_HANDOFF_ENABLED"] == "0")
        #expect(lan.environment(inheriting: [:], envFile: "# AUTH_HANDOFF_ENABLED=1\n")["AUTH_HANDOFF_ENABLED"] == "0")
        for file in ["AUTH_HANDOFF_ENABLED=0\n", "A=1\n  export AUTH_HANDOFF_ENABLED = 1", "AUTH_HANDOFF_ENABLED: 1"] {
            #expect(launch.environment(inheriting: ["AUTH_HANDOFF_ENABLED": "1"], envFile: file)["AUTH_HANDOFF_ENABLED"] == nil)
        }
        #expect(!EnvFile.sets("AUTH_HANDOFF", in: "AUTH_HANDOFF_ENABLED=1"))
    }

    @Test func theEnvFileDecidesTheLogLevelAndTheThreads() {
        let own = launch.environment(inheriting: ["LOG_LEVEL": "warn"], envFile: "# LOG_LEVEL=debug\n")
        #expect(own["LOG_LEVEL"] == "warn")
        #expect(own["OMP_NUM_THREADS"] == "1")
        #expect(own["OPENBLAS_NUM_THREADS"] == "1")
        let file = "LOG_LEVEL=debug\nOMP_NUM_THREADS=4\nOPENBLAS_NUM_THREADS=4\nLOCAL_AI_IDLE_MINUTES=0\n"
        let env = launch.environment(inheriting: ["LOG_LEVEL": "warn"], envFile: file)
        #expect(env["LOG_LEVEL"] == nil)
        #expect(env["OMP_NUM_THREADS"] == nil)
        #expect(env["OPENBLAS_NUM_THREADS"] == nil)
        #expect(env["LOCAL_AI_IDLE_MINUTES"] == "5")
    }

    @Test func ownsOnlyTheLlamaServerOfItsOwnEngine() {
        #expect(launch.ownsEngine(at: "/Users/a/Library/Application Support/Lemmary/local_ai/bin/llama-b11936/llama-server"))
        #expect(!launch.ownsEngine(at: "/Users/a/Library/Application Support/Lemmary/local_ai/bin/lit-1.0/lit"))
        #expect(!launch.ownsEngine(at: "/Users/a/Library/Application Support/Lemmary/local_ai-other/bin/llama-server"))
        #expect(!launch.ownsEngine(at: "/Users/a/Library/Application Support/eu.buldezir.lemmary.updatetest/local_ai/bin/llama-b11936/llama-server"))
        #expect(!launch.ownsEngine(at: "/opt/homebrew/bin/llama-server"))
    }
}

struct ProcessesTests {
    @Test func tellsWhoListensOnAPort() throws {
        let fd = socket(AF_INET, SOCK_STREAM, 0)
        defer { close(fd) }
        var address = sockaddr_in()
        address.sin_len = UInt8(MemoryLayout<sockaddr_in>.size)
        address.sin_family = sa_family_t(AF_INET)
        address.sin_addr.s_addr = inet_addr("127.0.0.1")
        var length = socklen_t(MemoryLayout<sockaddr_in>.size)
        try withUnsafeMutablePointer(to: &address) { pointer in
            try pointer.withMemoryRebound(to: sockaddr.self, capacity: 1) {
                try #require(bind(fd, $0, length) == 0)
                try #require(getsockname(fd, $0, &length) == 0)
            }
        }
        let port = Int(UInt16(bigEndian: address.sin_port))
        #expect(!Processes.listens(getpid(), onTCPPort: port), "bound, but not listening yet")
        try #require(listen(fd, 1) == 0)
        #expect(Processes.listens(getpid(), onTCPPort: port))
        #expect(!Processes.listens(getpid(), onTCPPort: port == 1 ? 2 : port - 1))
        #expect(!Processes.listens(1, onTCPPort: port), "another process's port")
    }

    @Test func findsItselfAmongTheProcesses() {
        #expect(Processes.all().contains(getpid()))
        #expect(Processes.path(of: getpid())?.isEmpty == false)
        #expect(Processes.path(of: 0) == nil)
    }
}

struct ChannelTests {
    @Test func theVersionSaysWhereABuildUpdatesFrom() {
        for version in ["2026.12.14", "2026.1.6", "2026.12.14-rc.1"] {
            #expect(Channel(version: version) == .release)
        }
        #expect(Channel(version: "main-1a2b3c4") == .main)
        for version in ["0.1", "", "main", "main-", "main-xyz", "0.1.2-6-gd609b51", "v2026.12.14"] {
            #expect(Channel(version: version) == .local)
        }
    }

    @Test func mainHasItsOwnFeedAndAReleaseThePlists() {
        #expect(Channel.release.feedURL == nil)
        #expect(Channel.local.feedURL == nil)
        #expect(Channel.main.feedURL?.contains("/releases/download/macos-main/") == true)
    }

    @Test func theServerIsNamedAsAnImageIs() {
        var main = ServerLaunch(port: 8095, lan: false, dataDir: URL(filePath: "/d"), localAIDir: URL(filePath: "/l"), publicDir: URL(filePath: "/p"))
        main.version = "main-1a2b3c4"
        main.revision = "1a2b3c4"
        let env = main.environment(inheriting: [:])
        #expect(env["LEMMARY_VERSION"] == "main")
        #expect(env["LEMMARY_REVISION"] == "1a2b3c4")
    }
}

struct AppIdentityTests {
    @Test func theReleaseKeepsItsNamesAndPort() {
        for id in [AppIdentity(bundleID: nil), AppIdentity(bundleID: "eu.buldezir.lemmary")] {
            #expect(id.name == "Lemmary")
            #expect(id.importFolderName == "Lemmary Import")
            #expect(id.defaultPort == 8095)
        }
    }

    @Test func anotherBundleIDSharesNothingWithIt() {
        let test = AppIdentity(bundleID: "eu.buldezir.lemmary.updatetest")
        #expect(test.name == "eu.buldezir.lemmary.updatetest")
        #expect(test.importFolderName == "Lemmary Import (eu.buldezir.lemmary.updatetest)")
        #expect(test.defaultPort == AppIdentity(bundleID: "eu.buldezir.lemmary.updatetest").defaultPort)
        #expect((8096..<8996).contains(test.defaultPort))
    }

    @Test func ownsOnlyTheServerOfACopyOfItself() throws {
        let root = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: root) }
        func server(_ app: String, bundleID: String) throws -> String {
            let contents = root.appending(path: "\(app)/Contents")
            try FileManager.default.createDirectory(at: contents.appending(path: "MacOS"), withIntermediateDirectories: true)
            try (["CFBundleIdentifier": bundleID] as NSDictionary).write(to: contents.appending(path: "Info.plist"))
            return contents.appending(path: "MacOS/lemmary-server").path
        }
        let installed = AppIdentity(bundleID: "eu.buldezir.lemmary")
        #expect(installed.ownsServer(at: try server("Lemmary.app", bundleID: "eu.buldezir.lemmary")))
        #expect(!installed.ownsServer(at: try server("Test.app", bundleID: "eu.buldezir.lemmary.updatetest")))
        #expect(!installed.ownsServer(at: "/usr/bin/true"))
        #expect(!installed.ownsServer(at: root.appending(path: "None.app/Contents/MacOS/lemmary-server").path))
    }
}

struct LogFileTests {
    @Test func tailIsWholeLinesOfThisRun() throws {
        let url = FileManager.default.temporaryDirectory.appending(path: UUID().uuidString)
        defer { try? FileManager.default.removeItem(at: url) }
        let earlier = "Error: an earlier run\n"
        try (earlier + "first\nsecond\nthird\n").write(to: url, atomically: true, encoding: .utf8)
        let start = UInt64(earlier.utf8.count)
        #expect(LogFile.tail(url, from: start) == "first\nsecond\nthird\n")
        #expect(LogFile.tail(url, from: start, bytes: 9) == "third\n")
        #expect(LogFile.tail(url, from: start, bytes: 3) == "")
        #expect(LogFile.tail(url, from: 1 << 20) == "")
    }
}

struct AdminAccountTests {
    @Test func namedAfterTheMacAccount() {
        #expect(AdminAccount.make(userName: "Sasha").email == "sasha@lemmary.local")
        #expect(AdminAccount.make(userName: "Jörg Ünal").email == "jrgnal@lemmary.local")
        #expect(AdminAccount.make(userName: "äö").email == "admin@lemmary.local")
    }

    @Test func passwordIsLongAndFresh() {
        let a = AdminAccount.make(userName: "a"), b = AdminAccount.make(userName: "a")
        #expect(a.password.count == 24)
        #expect(a.password != b.password)
    }

    @Test func signedInURLCarriesTheTokenInTheFragment() {
        let launch = ServerLaunch(port: 8095, lan: true, dataDir: URL(filePath: "/d"), localAIDir: URL(filePath: "/l"), publicDir: URL(filePath: "/p"))
        #expect(launch.signedInURL(token: "a.b-c_d").absoluteString == "http://localhost:8095/#auth=a.b-c_d")
        #expect(launch.api("/api/health").absoluteString == "http://127.0.0.1:8095/api/health")
    }
}

struct EnvFileTests {
    @Test func turnsTheMailboxAndLinkingOn() {
        let env = EnvFile.defaults
        #expect(!env.contains("INGEST_DIR="), "the panel owns the import folder")
        for line in [
            "INGEST_IMAP_ENABLED=1",
            "RELATED_LINKING_ENABLED=1",
            "NEAR_DUPLICATE_DETECTION_ENABLED=1",
        ] {
            #expect(env.split(separator: "\n").contains { $0 == line }, "missing \(line)")
        }
    }
}
