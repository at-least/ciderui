import CiderKit
import TypedHTML

/// What a page's one confirm dialog reads from the element that asks (decision 125): the go-ahead button's words,
/// the detail under the question, and whether the go-ahead destroys. The question is htmx's, the asking element's
/// `hx: Hx(confirm:)`: htmx raises `htmx:confirm` with it, which the page's script answers with its dialog, and asks
/// through the browser's `confirm()` where the script is not loaded. `ConsoleButton(confirm:)` writes it; any other
/// element that asks (a `Form`) takes `dataset: confirm.dataset`.
public struct ConsoleConfirm: Sendable {
  /// `data-confirm-action`, `data-confirm-detail` where there is a detail, `data-confirm-color="error"` where it
  /// destroys.
  public let dataset: [DataAttribute]

  public init(
    action: Words, detail: Words? = nil, destructive: Bool = false,
    fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(action, named: "ConsoleConfirm action")
    site.check(detail, named: "ConsoleConfirm detail")
    var dataset = [DataAttribute(name: Self.action, value: action, fileID: fileID, line: line)]
    if let detail {
      dataset.append(DataAttribute(name: Self.detail, value: detail, fileID: fileID, line: line))
    }
    if destructive {
      dataset.append(DataAttribute(name: Self.color, value: "error", fileID: fileID, line: line))
    }
    self.dataset = dataset
  }

  static let action: StaticString = "confirm-action"
  static let detail: StaticString = "confirm-detail"
  static let color: StaticString = "confirm-color"
}
