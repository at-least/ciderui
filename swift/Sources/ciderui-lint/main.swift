import CiderLintRules
import Foundation

// CiderLint's tool: each Swift file named is read and its findings printed as the compiler's errors, so a site's
// build fails on them.
var failed = false
for path in CommandLine.arguments.dropFirst() {
  let source: String
  do {
    source = try String(contentsOfFile: path, encoding: .utf8)
  } catch {
    FileHandle.standardError.write(Data("ciderui-lint: \(path): \(error)\n".utf8))
    exit(2)
  }
  for finding in siteFindings(source) {
    FileHandle.standardError.write(
      Data("\(path):\(finding.line): error: \(finding.problem): \(finding.fix)\n".utf8))
    failed = true
  }
}
exit(failed ? 1 : 0)
