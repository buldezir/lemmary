import Foundation

/// What keeps one copy of the app apart from another. A build with a bundle ID
/// of its own, such as one made to try an update, has its own data, log,
/// Keychain item and port, and so runs beside the installed app.
public struct AppIdentity: Sendable, Equatable {
    public static let releaseBundleID = "eu.buldezir.lemmary"

    public var bundleID: String

    public init(bundleID: String?) {
        self.bundleID = bundleID ?? Self.releaseBundleID
    }

    private var isRelease: Bool { bundleID == Self.releaseBundleID }

    /// Names the folders in Application Support and Logs, and the Keychain item.
    public var name: String { isRelease ? "Lemmary" : bundleID }

    public var importFolderName: String { isRelease ? "Lemmary Import" : "Lemmary Import (\(bundleID))" }

    /// 8095, or for another bundle ID a port of its own that every launch
    /// arrives at again.
    public var defaultPort: Int {
        guard !isRelease else { return 8095 }
        let hash = bundleID.utf8.reduce(UInt32(2_166_136_261)) { ($0 ^ UInt32($1)) &* 16_777_619 }
        return 8096 + Int(hash % 900)
    }

    /// Whether the executable at `path` is the server inside a copy of this
    /// app, whichever folder that copy is in.
    public func ownsServer(at path: String) -> Bool {
        let suffix = "/Contents/MacOS/lemmary-server"
        guard path.hasSuffix(suffix) else { return false }
        let info = URL(filePath: String(path.dropLast(suffix.count))).appending(path: "Contents/Info.plist")
        return NSDictionary(contentsOf: info)?["CFBundleIdentifier"] as? String == bundleID
    }
}

/// Where a build updates from, which its version says, as an image's does
/// (backend/internal/updatecheck): a release only ever moves to a newer
/// release, and a build of main to a newer build of main.
public enum Channel: Sendable, Equatable {
    /// A tag's build, such as 2026.12.14 or 2026.12.14-rc.1.
    case release
    /// Built from main, such as main-1a2b3c4.
    case main
    /// A local build, such as 0.1 or git describe's 0.1.2-6-gd609b51, which
    /// doesn't update.
    case local

    public init(version: String) {
        if version.wholeMatch(of: #/main-[0-9a-f]+/#) != nil {
            self = .main
        } else if version.wholeMatch(of: #/\d+\.\d+\.\d+(-[0-9A-Za-z.-]+)?/#) != nil, !version.contains(#/-\d+-g[0-9a-f]+$/#) {
            self = .release
        } else {
            self = .local
        }
    }

    /// The feed to read in place of Info.plist's SUFeedURL, which is the
    /// releases': .github/workflows/macos.yml keeps both.
    public var feedURL: String? {
        self == .main ? "https://github.com/buldezir/lemmary/releases/download/macos-main/Lemmary-macOS-appcast.xml" : nil
    }

    /// LEMMARY_VERSION, as the images name themselves.
    public func serverVersion(_ version: String) -> String? {
        switch self {
        case .release: "v" + version
        case .main: "main"
        case .local: nil
        }
    }
}

/// How the bundled `lemmary` binary is started: its command line, its
/// environment, and where people reach it.
public struct ServerLaunch: Sendable, Equatable {
    public var port: Int
    /// Listen on every interface, so phones and other computers can open it.
    public var lan: Bool
    public var dataDir: URL
    public var localAIDir: URL
    public var publicDir: URL
    /// The folder whose files are imported (INGEST_DIR); nil imports none.
    public var importDir: URL?
    /// The app's version, such as 2026.12.14 or main-1a2b3c4.
    public var version: String?
    public var revision: String?

    public init(port: Int, lan: Bool, dataDir: URL, localAIDir: URL, publicDir: URL, importDir: URL? = nil,
                version: String? = nil, revision: String? = nil) {
        self.port = port
        self.lan = lan
        self.dataDir = dataDir
        self.localAIDir = localAIDir
        self.publicDir = publicDir
        self.importDir = importDir
        self.version = version
        self.revision = revision
    }

    public var arguments: [String] {
        [
            "serve",
            "--http=\(lan ? "0.0.0.0" : "127.0.0.1"):\(port)",
            "--dir=\(dataDir.path)",
            "--publicDir=\(publicDir.path)",
        ]
    }

    /// `localhost` rather than 127.0.0.1: a passkey needs a host name.
    public var url: URL { URL(string: "http://localhost:\(port)")! }

    /// The server's own API, on loopback whichever interfaces it listens on.
    public func api(_ path: String) -> URL { URL(string: "http://127.0.0.1:\(port)\(path)")! }

    /// Whether the executable at `path` is the llama-server of this copy's
    /// Engine, which nothing but its server starts.
    public func ownsEngine(at path: String) -> Bool {
        let dir = localAIDir.path.hasSuffix("/") ? localAIDir.path : localAIDir.path + "/"
        return path.hasPrefix(dir) && path.hasSuffix("/llama-server")
    }

    /// Opens Lemmary signed in to the session `token` is: the web app adopts
    /// it from the fragment, which the browser never sends to the server.
    public func signedInURL(token: String) -> URL { URL(string: "\(url.absoluteString)/#auth=\(token)")! }

    /// The app's own environment with what the server needs on a Mac. A `.env`
    /// in the working directory, whose text is `envFile`, adds to it. The
    /// server never lets one replace what its environment already has, so a
    /// variable the `.env` may decide is left out when it names it.
    public func environment(inheriting base: [String: String], envFile: String = "") -> [String: String] {
        var env = base
        func unlessTheEnvFileSets(_ key: String, _ value: String) {
            env[key] = EnvFile.sets(key, in: envFile) ? nil : value
        }
        env["LOCAL_AI_DIR"] = localAIDir.path
        // Chosen in the panel, so the panel is where it changes.
        if let importDir { env["INGEST_DIR"] = importDir.path }
        // Sparkle updates the app; the server's check looks for Docker images.
        env["UPDATE_CHECK_ENABLED"] = "0"
        // Open Lemmary signs the owner in with a link. Once other devices are
        // let in, other people may have accounts, and such a link could sign
        // the owner into one of theirs.
        unlessTheEnvFileSets("AUTH_HANDOFF_ENABLED", lan ? "0" : "1")
        // A desktop's memory is shared with everything else on it, and the
        // embedder starts again in a fraction of a second on Apple silicon.
        env["LOCAL_AI_IDLE_MINUTES"] = "5"
        // As in the image: one thread apiece, or a vector search starts one
        // per core inside a server that is already busy.
        unlessTheEnvFileSets("OPENBLAS_NUM_THREADS", "1")
        unlessTheEnvFileSets("OMP_NUM_THREADS", "1")
        unlessTheEnvFileSets("LOG_LEVEL", env["LOG_LEVEL"] ?? "info")
        if let version, let named = Channel(version: version).serverVersion(version) { env["LEMMARY_VERSION"] = named }
        if let revision { env["LEMMARY_REVISION"] = revision }
        return env
    }
}

/// The features Lemmary for Mac turns on, as the `.env` the server reads from
/// its working directory: written once, then the owner's to edit.
public enum EnvFile {
    public static let defaults = """
        # Written by Lemmary for Mac on its first launch. Edit it, then choose
        # Restart in the menu bar panel; 0 turns a feature off. The import
        # folder is chosen in the panel.

        # Attachments from a mailbox, set up in Admin -> Ingest.
        INGEST_IMAP_ENABLED=1

        # Links an invoice to its reminder and receipt: by reference numbers,
        # and by meaning once embeddings are set up.
        RELATED_LINKING_ENABLED=1

        # Marks a near-duplicate, such as a scan of a PDF already mailed in, for
        # review. Read on the first boot only; then it is Admin -> Duplicates.
        NEAR_DUPLICATE_DETECTION_ENABLED=1

        """

    /// Whether a `.env` gives `key` a value, in any of the ways godotenv reads.
    public static func sets(_ key: String, in file: String) -> Bool {
        file.split(whereSeparator: \.isNewline).contains { line in
            var line = line.drop(while: \.isWhitespace)
            if line.hasPrefix("export ") { line = line.dropFirst(7).drop(while: \.isWhitespace) }
            guard line.hasPrefix(key) else { return false }
            let rest = line.dropFirst(key.count).drop(while: \.isWhitespace)
            return rest.hasPrefix("=") || rest.hasPrefix(":")
        }
    }
}

/// Restart pacing for the server: 1s, 2s, 4s… up to a minute, and back to the
/// start once a run has lasted long enough to count as healthy.
public struct Backoff: Sendable, Equatable {
    public private(set) var attempt = 0

    public init() {}

    public mutating func next() -> TimeInterval {
        defer { attempt += 1 }
        return min(60, pow(2, Double(min(attempt, 16))))
    }

    public mutating func reset() {
        attempt = 0
    }
}

/// The admin the app creates on the first launch, so that nobody has to sign
/// up to their own Mac: named after the macOS account, with a random password
/// that only the Keychain holds.
public struct AdminAccount: Sendable, Equatable {
    public var email: String
    public var password: String

    public init(email: String, password: String) {
        self.email = email
        self.password = password
    }

    public static func make(userName: String) -> AdminAccount {
        let local = String(userName.lowercased().unicodeScalars
            .filter { CharacterSet(charactersIn: "abcdefghijklmnopqrstuvwxyz0123456789._-").contains($0) }
            .map(Character.init))
        let alphabet = Array("abcdefghijkmnopqrstuvwxyzABCDEFGHJKLMNPQRSTUVWXYZ23456789")
        var rng = SystemRandomNumberGenerator()
        let password = String((0..<24).map { _ in alphabet.randomElement(using: &rng)! })
        return AdminAccount(email: (local.isEmpty ? "admin" : local) + "@lemmary.local", password: password)
    }
}

public enum ServerLog {
    /// Why the server stopped, from what its last run logged: the last of
    /// slog's JSON lines at the error level, or a line Go or the server's
    /// start writes when it gives up. A line that only mentions an error
    /// isn't one.
    public static func lastError(in log: String) -> String? {
        for line in log.split(separator: "\n").reversed() {
            if let data = line.data(using: .utf8),
               let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any] {
                guard (json["level"] as? String)?.hasPrefix("ERROR") == true, let msg = json["msg"] as? String else { continue }
                let detail = (json["error"] as? String).map { ": \($0)" } ?? ""
                return String((msg + detail).prefix(200))
            }
            if line.prefixMatch(of: #/(\d{4}\/\d\d\/\d\d \d\d:\d\d:\d\d )?(Error|panic|fatal error|boot|config): /#) != nil {
                return String(line.prefix(200))
            }
        }
        return nil
    }
}
