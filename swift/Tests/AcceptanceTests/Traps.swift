import Testing

// An exit test's trap names its `#expect` line: the macro moves the body into a function of its own.

func expectTrap(
  _ result: ExitTest.Result?, line: Int, saying words: String,
  sourceLocation: SourceLocation = #_sourceLocation
) {
  let stderr = String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
  #expect(
    stderr.contains("\(sourceLocation.fileID):\(line): "), "stderr: \(stderr)",
    sourceLocation: sourceLocation)
  #expect(stderr.contains(words), "stderr: \(stderr)", sourceLocation: sourceLocation)
}
