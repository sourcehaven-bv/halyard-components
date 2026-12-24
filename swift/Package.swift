// swift-tools-version: 6.0
import PackageDescription

// The Halyard core package is the halyard repository. During development it
// is pinned to a pushed commit; a release depends on a tagged version.
// Buttermilk, the native Markdown editor, is pinned to a commit too, and so
// is the version of swift-markdown it parses with. Package.resolved is
// committed so that the security scan can read the versions in use.
let package = Package(
    name: "HalyardComponents",
    platforms: [.iOS(.v17), .macOS(.v14)],
    products: [
        .library(name: "HalyardComponents", targets: ["HalyardComponents"]),
        .library(name: "HalyardSettings", targets: ["HalyardSettings"]),
    ],
    dependencies: [
        .package(url: "https://github.com/sourcehaven-bv/halyard", revision: "651dc23eebbee21c93952e9694a62733495ec4e6"),
        .package(url: "https://github.com/vloothuis/buttermilk", revision: "25d7ff19a9af9272d4e720a7a4a9dfd630238434"),
        .package(url: "https://github.com/swiftlang/swift-markdown.git", exact: "0.9.0"),
        .package(url: "https://github.com/swiftlang/swift-cmark.git", exact: "0.9.0"),
    ],
    targets: [
        .target(name: "HalyardComponents", dependencies: [
            .product(name: "Halyard", package: "Halyard"),
            .product(name: "HalyardUI", package: "Halyard"),
            .product(name: "ButtermilkCore", package: "buttermilk"),
            .product(name: "ButtermilkView", package: "buttermilk"),
            .product(name: "ButtermilkMarkdown", package: "buttermilk"),
            .product(name: "Markdown", package: "swift-markdown"),
            .product(name: "cmark-gfm", package: "swift-cmark"),
        ]),
        .target(name: "HalyardSettings"),
        .testTarget(name: "HalyardComponentsTests", dependencies: ["HalyardComponents"]),
        .testTarget(name: "HalyardSettingsTests", dependencies: ["HalyardSettings"]),
    ]
)
