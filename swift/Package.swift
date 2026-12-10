// swift-tools-version: 6.2
import PackageDescription

let strict: [SwiftSetting] = [.treatAllWarnings(as: .error)]
// Decision 13: the compiler requires each public type of the library to say whether it is Sendable.
let library = strict + [.treatWarning("ExplicitSendable", as: .error)]
let typedHTML: Target.Dependency = .product(name: "TypedHTML", package: "swift-typed-html")

let package = Package(
  name: "swift-ciderui",
  // TypedHTML's floor (its Hx timings are Duration).
  platforms: [.macOS(.v13)],
  products: [
    .library(name: "CiderSite", targets: ["CiderSite"]),
    .library(name: "CiderConsole", targets: ["CiderConsole"]),
    .library(name: "CiderIcons", targets: ["CiderIcons"]),
    // Decision 18: `Words`, which both sets take; the rest of CiderKit is `package`.
    .library(name: "CiderKit", targets: ["CiderKit"]),
  ],
  dependencies: [
    // Decision 1: a local path until TypedHTML is pushed; then its URL and a version.
    .package(path: "../swift-typed-html")
  ],
  targets: [
    // Decision 1: what the sets share, `package` to them, but `Words`.
    .target(name: "CiderKit", dependencies: [typedHTML], swiftSettings: library),
    .target(name: "CiderSite", dependencies: ["CiderKit", typedHTML], swiftSettings: library),
    .target(
      name: "CiderConsole", dependencies: ["CiderKit", "CiderIcons", typedHTML],
      swiftSettings: library),
    .target(name: "CiderIcons", dependencies: [typedHTML], swiftSettings: library),
    .executableTarget(name: "generate", swiftSettings: strict),
    // What the sets' example tests share (decisions 2 and 3): ciderui's files and the markup's equality.
    .target(
      name: "ExampleSupport", dependencies: [typedHTML], path: "Tests/ExampleSupport",
      swiftSettings: strict),
    .testTarget(
      name: "CiderSiteTests",
      dependencies: ["CiderSite", "CiderKit", "CiderIcons", "ExampleSupport", typedHTML],
      swiftSettings: strict),
    .testTarget(
      name: "CiderConsoleTests",
      dependencies: ["CiderConsole", "CiderKit", "CiderIcons", "ExampleSupport", typedHTML],
      swiftSettings: strict),
    .testTarget(
      name: "CiderIconsTests", dependencies: ["CiderIcons", "generate", typedHTML],
      swiftSettings: strict),
    .testTarget(name: "SourceRulesTests", swiftSettings: strict),
  ]
)
