import PackagePlugin

/// `ciderui-lint` over a site's target on every build (decision 104): a `cui-` name or a theme slot's utility in its
/// sources is the build's error, naming what to write.
@main
struct CiderLint: BuildToolPlugin {
  func createBuildCommands(context: PluginContext, target: Target) throws -> [Command] {
    guard let module = target.sourceModule else { return [] }
    let sources = module.sourceFiles(withSuffix: "swift").map(\.url)
    guard !sources.isEmpty else { return [] }
    return [
      .buildCommand(
        displayName: "ciderui-lint \(target.name)",
        executable: try context.tool(named: "ciderui-lint").url,
        arguments: sources.map(\.path), inputFiles: sources, outputFiles: [])
    ]
  }
}
