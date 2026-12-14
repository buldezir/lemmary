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
        local.version = nil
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
        """#
        #expect(ServerLog.lastError(in: json) == "migrations failed: disk full")
        let plain = "2026/12/14 00:45:20 INFO ready\nError: listen tcp 127.0.0.1:8095: bind: address already in use\n"
        #expect(ServerLog.lastError(in: plain) == "Error: listen tcp 127.0.0.1:8095: bind: address already in use")
        #expect(ServerLog.lastError(in: "all fine\n") == nil)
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
        #expect(launch.environment(inheriting: [:])["AUTH_HANDOFF_ENABLED"] == "1")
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
