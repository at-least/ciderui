// swift-tools-version: 6.2
import PackageDescription

let strict: [SwiftSetting] = [.treatAllWarnings(as: .error)]
let library = strict + [.treatWarning("ExplicitSendable", as: .error)]
// TypedHTML's decision 40 backstop, on the targets no product holds (a package used by URL refuses unsafe flags).
let gated = strict + [.unsafeFlags(["-Xfrontend", "-warn-long-expression-type-checking=500"])]
let typedHTML: Target.Dependency = .product(name: "TypedHTML", package: "swift-typed-html")
let lint: [Target.PluginUsage] = [.plugin(name: "TypedHTMLLint", package: "swift-typed-html")]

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
    .target(name: "CiderKit", dependencies: [typedHTML], swiftSettings: library, plugins: lint),
    .target(
      name: "CiderSite", dependencies: ["CiderKit", typedHTML], swiftSettings: library,
      plugins: lint),
    .target(
      name: "CiderConsole", dependencies: ["CiderKit", "CiderIcons", typedHTML],
      swiftSettings: library, plugins: lint),
    .target(name: "CiderIcons", dependencies: [typedHTML], swiftSettings: library, plugins: lint),
    .executableTarget(name: "generate", swiftSettings: gated),
    .target(
      name: "ExampleSupport", dependencies: [typedHTML], path: "Tests/ExampleSupport",
      swiftSettings: gated, plugins: lint),
    .testTarget(
      name: "CiderSiteTests",
      dependencies: ["CiderSite", "CiderKit", "CiderIcons", "ExampleSupport", typedHTML],
      swiftSettings: gated, plugins: lint),
    .testTarget(
      name: "CiderConsoleTests",
      dependencies: ["CiderConsole", "CiderIcons", "ExampleSupport", typedHTML],
      swiftSettings: gated, plugins: lint),
    .testTarget(
      name: "CiderIconsTests", dependencies: ["CiderIcons", "generate", typedHTML],
      swiftSettings: gated, plugins: lint),
    .testTarget(
      name: "SourceRulesTests",
      dependencies: [.product(name: "SourceRules", package: "swift-typed-html")],
      swiftSettings: gated),
  ]
)
