import AppKit
import LemmaryKit
import Security

/// The admin the app creates on the first launch, and signing the browser in
/// to it. The password lives in the login Keychain, as "Lemmary".
enum Account {
    private static let service = Paths.identity.name

    /// Creates the admin while the server has none. The password is kept
    /// before the account is made: an account whose password is lost locks
    /// its owner out.
    static func ensure(_ launch: ServerLaunch) async {
        guard let status = await call(launch.api("/api/app/setup/status")), status["needs_admin"] as? Bool == true,
              let account = stored() ?? store(AdminAccount.make(userName: NSUserName())) else { return }
        let body = ["email": account.email, "password": account.password, "passwordConfirm": account.password]
        if await call(launch.api("/api/app/setup/admin"), body: body) == nil {
            NSLog("Lemmary: could not create the admin \(account.email); the setup wizard will ask")
        }
    }

    /// Lemmary's address, signed in when the server adopts a session from a
    /// link and the Keychain still has a password it takes; someone who
    /// changed it signs in themselves.
    static func signedInURL(_ launch: ServerLaunch) async -> URL {
        guard let meta = await call(launch.api("/api/app/meta")), meta["auth_handoff"] as? Bool == true,
              let account = stored(),
              let reply = await call(launch.api("/api/collections/users/auth-with-password"),
                                     body: ["identity": account.email, "password": account.password]),
              let token = reply["token"] as? String else { return launch.url }
        return launch.signedInURL(token: token)
    }

    private static func call(_ url: URL, body: [String: String]? = nil) async -> [String: Any]? {
        var request = URLRequest(url: url)
        request.timeoutInterval = 10
        if let body {
            request.httpMethod = "POST"
            request.setValue("application/json", forHTTPHeaderField: "Content-Type")
            request.httpBody = try? JSONSerialization.data(withJSONObject: body)
        }
        guard let (data, response) = try? await URLSession.shared.data(for: request),
              let code = (response as? HTTPURLResponse)?.statusCode, (200..<300).contains(code) else { return nil }
        return try? JSONSerialization.jsonObject(with: data) as? [String: Any]
    }

    private static func stored() -> AdminAccount? {
        let query: [CFString: Any] = [
            kSecClass: kSecClassGenericPassword,
            kSecAttrService: service,
            kSecReturnAttributes: true,
            kSecReturnData: true,
            kSecMatchLimit: kSecMatchLimitOne,
        ]
        var item: CFTypeRef?
        guard SecItemCopyMatching(query as CFDictionary, &item) == errSecSuccess,
              let found = item as? [CFString: Any],
              let email = found[kSecAttrAccount] as? String,
              let data = found[kSecValueData] as? Data else { return nil }
        return AdminAccount(email: email, password: String(decoding: data, as: UTF8.self))
    }

    private static func store(_ account: AdminAccount) -> AdminAccount? {
        let item: [CFString: Any] = [
            kSecClass: kSecClassGenericPassword,
            kSecAttrService: service,
            kSecAttrLabel: service,
            kSecAttrAccount: account.email,
            kSecValueData: Data(account.password.utf8),
        ]
        let status = SecItemAdd(item as CFDictionary, nil)
        guard status == errSecSuccess else {
            NSLog("Lemmary: could not keep the admin's password in the Keychain (\(status))")
            return nil
        }
        return account
    }
}

extension NSImage {
    /// The logo (public/favicon.svg) as a menu bar template: its square, with
    /// the L cut out, at half the logo's 32-unit size.
    @MainActor static let lemmaryMark: NSImage = {
        let image = NSImage(size: NSSize(width: 16, height: 16), flipped: true) { _ in
            let path = NSBezierPath(roundedRect: NSRect(x: 0, y: 0, width: 16, height: 16), xRadius: 1, yRadius: 1)
            let letter = NSBezierPath()
            letter.move(to: NSPoint(x: 5, y: 4))
            let corners: [NSPoint] = [.init(x: 7, y: 4), .init(x: 7, y: 11), .init(x: 11, y: 11), .init(x: 11, y: 12.5), .init(x: 5, y: 12.5)]
            corners.forEach(letter.line(to:))
            letter.close()
            path.append(letter)
            path.windingRule = .evenOdd
            NSColor.black.setFill()
            path.fill()
            return true
        }
        image.isTemplate = true
        return image
    }()
}
