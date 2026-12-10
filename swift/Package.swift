// swift-tools-version: 6.2
import PackageDescription

let strict: [SwiftSetting] = [.treatAllWarnings(as: .error)]
// Decision 13: the compiler requires each public type of the library to say whether it is Sendable.
let library = strict + [.treatWarning("ExplicitSendable", as: .error)]

let package = Package(
  name: "swift-ciderui",
  // TypedHTML's floor (its Hx timings are Duration).
  platforms: [.macOS(.v13)],
  products: [
    .library(name: "CiderSite", targets: ["CiderSite"]),
    .library(name: "CiderIcons", targets: ["CiderIcons"]),
  ],
  dependencies: [
    // Decision 1: a local path until TypedHTML is pushed; then its URL and a version.
    .package(path: "../swift-typed-html")
  ],
  targets: [
    .target(
      name: "CiderSite",
      dependencies: [.product(name: "TypedHTML", package: "swift-typed-html")],
      swiftSettings: library),
    .target(
      name: "CiderIcons",
      dependencies: [.product(name: "TypedHTML", package: "swift-typed-html")],
      swiftSettings: library),
    .executableTarget(name: "generate", swiftSettings: strict),
    .testTarget(
      name: "CiderSiteTests",
      dependencies: [
        "CiderSite", "CiderIcons", .product(name: "TypedHTML", package: "swift-typed-html"),
      ],
      swiftSettings: strict),
    .testTarget(
      name: "CiderIconsTests",
      dependencies: [
        "CiderIcons", "generate", .product(name: "TypedHTML", package: "swift-typed-html"),
      ],
      swiftSettings: strict),
    .testTarget(name: "SourceRulesTests", swiftSettings: strict),
  ]
)
