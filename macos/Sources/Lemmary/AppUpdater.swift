import AppKit
import LemmaryKit
import Observation
import Sparkle

/// The app's updates, through Sparkle: it reads its channel's feed (the
/// releases' is SUFeedURL, main's is `Channel.feedURL`; Scripts/appcast.sh
/// writes both) once a day, shows the new
/// version's notes and installs it. An update that a daily check finds while
/// the app is in the background doesn't put a window in front of the user's
/// work: it waits in the menu bar panel, where choosing it opens Sparkle's
/// dialog. Installing quits the app, which stops the server for the few
/// seconds until the new version has started it again. A local build, version
/// 0.1, doesn't update.
@MainActor @Observable
final class AppUpdater: NSObject {
    static let shared = AppUpdater()

    let channel: Channel
    var updates: Bool { channel != .local }
    /// The version a daily check found, until the user looks at it.
    private(set) var available: String?
    /// False while a check or an update is under way.
    private(set) var canCheck = false

    @ObservationIgnored private var controller: SPUStandardUpdaterController?
    @ObservationIgnored private var observation: NSKeyValueObservation?

    private override init() {
        let version = Bundle.main.object(forInfoDictionaryKey: "CFBundleShortVersionString") as? String ?? ""
        channel = Channel(version: version)
        super.init()
    }

    /// Starts the daily checks, once, when the app launches.
    func start() {
        guard updates, controller == nil else { return }
        let controller = SPUStandardUpdaterController(startingUpdater: true, updaterDelegate: self, userDriverDelegate: self)
        self.controller = controller
        observation = controller.updater.observe(\.canCheckForUpdates, options: [.initial, .new]) { [weak self] updater, _ in
            MainActor.assumeIsolated { self?.canCheck = updater.canCheckForUpdates }
        }
    }

    func checkForUpdates() {
        NSApp.activate()
        controller?.checkForUpdates(nil)
    }

    /// The menu item that offers the update a daily check found, or a check.
    var menuTitle: String {
        available.map { String(localized: "Update to \($0)…") } ?? String(localized: "Check for Updates…")
    }

    var checksAutomatically: Bool {
        get {
            access(keyPath: \.checksAutomatically)
            return controller?.updater.automaticallyChecksForUpdates ?? false
        }
        set {
            withMutation(keyPath: \.checksAutomatically) { controller?.updater.automaticallyChecksForUpdates = newValue }
        }
    }

    var downloadsAutomatically: Bool {
        get {
            access(keyPath: \.downloadsAutomatically)
            return controller?.updater.automaticallyDownloadsUpdates ?? false
        }
        set {
            withMutation(keyPath: \.downloadsAutomatically) { controller?.updater.automaticallyDownloadsUpdates = newValue }
        }
    }
}

extension AppUpdater: SPUUpdaterDelegate {
    func feedURLString(for updater: SPUUpdater) -> String? {
        channel.feedURL
    }
}

extension AppUpdater: @preconcurrency SPUStandardUserDriverDelegate {
    var supportsGentleScheduledUpdateReminders: Bool { true }

    /// Sparkle shows an update itself when the app is in focus anyway, such
    /// as just after launch; otherwise the menu offers it.
    func standardUserDriverShouldHandleShowingScheduledUpdate(_ update: SUAppcastItem, andInImmediateFocus immediateFocus: Bool) -> Bool {
        immediateFocus
    }

    func standardUserDriverWillHandleShowingUpdate(_ handleShowingUpdate: Bool, forUpdate update: SUAppcastItem, state: SPUUserUpdateState) {
        if !handleShowingUpdate { available = update.displayVersionString }
    }

    func standardUserDriverDidReceiveUserAttention(forUpdate update: SUAppcastItem) {
        available = nil
    }

    func standardUserDriverWillFinishUpdateSession() {
        available = nil
    }
}
