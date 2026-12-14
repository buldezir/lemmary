import Foundation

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
    /// A release's version, such as 2026.12.14; nil for a local build.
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

    /// Opens Lemmary signed in to the session `token` is: the web app adopts
    /// it from the fragment, which the browser never sends to the server.
    public func signedInURL(token: String) -> URL { URL(string: "\(url.absoluteString)/#auth=\(token)")! }

    /// The app's own environment with what the server needs on a Mac. A `.env`
    /// in the working directory adds to it but cannot override these.
    public func environment(inheriting base: [String: String]) -> [String: String] {
        var env = base
        env["LOCAL_AI_DIR"] = localAIDir.path
        // Chosen in the panel, so the panel is where it changes.
        if let importDir { env["INGEST_DIR"] = importDir.path }
        // Sparkle updates the app; the server's check looks for Docker images.
        env["UPDATE_CHECK_ENABLED"] = "0"
        // Every account is the Mac owner's, and Open Lemmary signs them in.
        env["AUTH_HANDOFF_ENABLED"] = "1"
        // A desktop's memory is shared with everything else on it, and the
        // embedder starts again in a fraction of a second on Apple silicon.
        env["LOCAL_AI_IDLE_MINUTES"] = "5"
        // As in the image: one thread apiece, or a vector search starts one
        // per core inside a server that is already busy.
        env["OPENBLAS_NUM_THREADS"] = "1"
        env["OMP_NUM_THREADS"] = "1"
        env["LOG_LEVEL"] = env["LOG_LEVEL"] ?? "info"
        if let version { env["LEMMARY_VERSION"] = "v" + version }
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
    /// Why the server stopped, from the end of its log: the last line that
    /// reports an error, its message when it is one of slog's JSON lines.
    public static func lastError(in log: String) -> String? {
        guard let line = log.split(separator: "\n").last(where: { $0.localizedCaseInsensitiveContains("error") }) else {
            return nil
        }
        if let data = line.data(using: .utf8),
           let json = try? JSONSerialization.jsonObject(with: data) as? [String: Any],
           let msg = json["msg"] as? String {
            let detail = (json["error"] as? String).map { ": \($0)" } ?? ""
            return String((msg + detail).prefix(200))
        }
        return String(line.prefix(200))
    }
}
