import Testing

// An exit test's trap names its `#expect` line: the macro moves the body into a function of its own. Each test reads
// the trap's standard error and checks its file (`#fileID`), its line and its words itself.

/// What the exited process wrote to its standard error, as text.
func standardError(of result: ExitTest.Result?) -> String {
  String(decoding: result?.standardErrorContent ?? [], as: UTF8.self)
}
