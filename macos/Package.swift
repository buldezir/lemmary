// swift-tools-version: 6.2

import PackageDescription

let package = Package(
    name: "Lemmary",
    platforms: [.macOS(.v14)],
    products: [
        .executable(name: "Lemmary", targets: ["Lemmary"]),
    ],
    dependencies: [
        // The app's updater; Scripts/appcast.sh writes its feed.
        .package(url: "https://github.com/sparkle-project/Sparkle", .upToNextMinor(from: "2.10.0")),
    ],
    targets: [
        // What the app decides without a window: the server's command line and
        // environment, its restart pauses, the log file. The half with tests.
        .target(name: "LemmaryKit", path: "Sources/LemmaryKit"),
        .executableTarget(
            name: "Lemmary",
            dependencies: [
                "LemmaryKit",
                .product(name: "Sparkle", package: "Sparkle"),
            ],
            path: "Sources/Lemmary",
            linkerSettings: [
                .linkedFramework("AppKit"),
                .linkedFramework("SwiftUI"),
                .linkedFramework("ServiceManagement"),
            ]
        ),
        .testTarget(name: "LemmaryKitTests", dependencies: ["LemmaryKit"], path: "Tests/LemmaryKitTests"),
    ]
)
