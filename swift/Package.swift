// swift-tools-version: 6.2
import PackageDescription

let strict: [SwiftSetting] = [.treatAllWarnings(as: .error)]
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
  ],
  dependencies: [
    .package(path: "../swift-typed-html")
  ],
  targets: [
    .target(name: "CiderKit", dependencies: [typedHTML], swiftSettings: library),
    .target(name: "CiderSite", dependencies: ["CiderKit", typedHTML], swiftSettings: library),
    .target(
      name: "CiderConsole", dependencies: ["CiderKit", "CiderIcons", typedHTML],
      swiftSettings: library),
    .target(name: "CiderIcons", dependencies: [typedHTML], swiftSettings: library),
    .executableTarget(name: "generate", swiftSettings: strict),
    .target(
      name: "ExampleSupport", dependencies: [typedHTML], path: "Tests/ExampleSupport",
      swiftSettings: strict),
    .testTarget(
      name: "CiderSiteTests",
      dependencies: ["CiderSite", "CiderKit", "CiderIcons", "ExampleSupport", typedHTML],
      swiftSettings: strict),
    .testTarget(
      name: "CiderConsoleTests",
      dependencies: ["CiderConsole", "CiderIcons", "ExampleSupport", typedHTML],
      swiftSettings: strict),
    .testTarget(
      name: "CiderIconsTests", dependencies: ["CiderIcons", "generate", typedHTML],
      swiftSettings: strict),
    .testTarget(name: "SourceRulesTests", swiftSettings: strict),
  ]
)
