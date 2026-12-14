import AppKit
import SwiftUI

@main
struct LemmaryApp: App {
    @NSApplicationDelegateAdaptor(AppDelegate.self) private var delegate

    var body: some Scene {
        MenuBarExtra {
            PanelView()
                .environment(delegate.server)
        } label: {
            if delegate.server.status.isFailed {
                Image(systemName: "exclamationmark.triangle")
            } else {
                Image(nsImage: .lemmaryMark)
            }
        }
        .menuBarExtraStyle(.window)
    }
}

@MainActor
final class AppDelegate: NSObject, NSApplicationDelegate {
    /// Owned here rather than in the `App` struct: a scene's state is rebuilt
    /// more freely than a delegate is, and this object owns the server process.
    let server = Server()

    func applicationDidFinishLaunching(_ notification: Notification) {
        NSApp.setActivationPolicy(.accessory)

        // A second copy would fight the first for the port and the database,
        // so it hands over and leaves.
        let mine = NSRunningApplication.current
        if let other = NSRunningApplication.runningApplications(withBundleIdentifier: Bundle.main.bundleIdentifier ?? "")
            .first(where: { $0.processIdentifier != mine.processIdentifier }) {
            other.activate()
            NSApp.terminate(nil)
            return
        }

        AppUpdater.shared.start()
        server.start()
    }

    func applicationWillTerminate(_ notification: Notification) {
        server.stopAndWait()
    }
}

extension ServerStatus {
    var isFailed: Bool {
        if case .failed = self { return true }
        return false
    }
}

struct PanelView: View {
    @Environment(Server.self) private var server
    @State private var loginItem = LoginItem.isEnabled
    @State private var lanAddress = HostInfo.lanIPv4()
    private let updater = AppUpdater.shared

    var body: some View {
        @Bindable var server = server
        VStack(alignment: .leading, spacing: 12) {
            HStack(spacing: 6) {
                Text("Lemmary").font(.headline)
                Spacer()
                Circle().fill(Color(nsColor: server.status.color)).frame(width: 8, height: 8)
                Text(server.status.label)
                    .font(.callout)
                    .foregroundStyle(.secondary)
                    .lineLimit(3)
                    .textSelection(.enabled)
            }

            Button {
                server.open()
            } label: {
                Text("Open Lemmary").frame(maxWidth: .infinity)
            }
            .buttonStyle(.borderedProminent)
            .controlSize(.large)
            .disabled(server.status != .ready)

            Toggle("Open at login", isOn: $loginItem)
                .onChange(of: loginItem) { _, enabled in
                    LoginItem.set(enabled)
                    loginItem = LoginItem.isEnabled
                }
            Toggle("Allow other devices on this network", isOn: $server.lan)
            if server.lan {
                Text(lanAddress.map { "http://\($0):\(server.launch.port)" } ?? String(localized: "No network connection"))
                    .font(.callout.monospaced())
                    .textSelection(.enabled)
                    .foregroundStyle(.secondary)
            }

            Divider()

            VStack(alignment: .leading, spacing: 2) {
                HStack {
                    Text("Import folder")
                    Spacer()
                    Button("Show") { NSWorkspace.shared.open(server.importDir) }
                    Button("Change…") { server.chooseImportFolder() }
                }
                .controlSize(.small)
                Text((server.importDir.path as NSString).abbreviatingWithTildeInPath)
                    .font(.callout)
                    .foregroundStyle(.secondary)
                    .lineLimit(1)
                    .truncationMode(.middle)
            }
            .help("Files put in this folder become documents, and its subfolders become their tags.")

            Divider()

            HStack {
                Button("Data") { NSWorkspace.shared.open(Paths.appSupport) }
                Button("Logs") { NSWorkspace.shared.activateFileViewerSelecting([Paths.log]) }
                Button("Restart") { server.restart() }
                if updater.isRelease {
                    Button(updater.menuTitle) { updater.checkForUpdates() }
                        .disabled(!updater.canCheck && updater.available == nil)
                }
                Spacer()
                Button("Quit") { NSApp.terminate(nil) }
            }
            .controlSize(.small)
        }
        .padding(14)
        .frame(width: 320)
        .onAppear {
            loginItem = LoginItem.isEnabled
            lanAddress = HostInfo.lanIPv4()
        }
    }
}
