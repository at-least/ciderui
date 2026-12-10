/// A role's color, which a badge, a banner and a status take: a badge of none is neutral (`nil`); a banner and a status
/// require one, as the code picks it (ciderui decision 75).
public enum ConsoleColor: Sendable {
  case info
  case success
  case warning
  case error

  var value: String {
    switch self {
    case .info: "info"
    case .success: "success"
    case .warning: "warning"
    case .error: "error"
    }
  }
}
