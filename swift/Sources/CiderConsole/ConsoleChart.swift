import CiderKit
import TypedHTML

/// A bar chart of counts, laid out by the kit: the page gives each bar's words and value, in the order they stand. The
/// scale and the axis are hidden from assistive technology, so `ariaLabel` says what the chart shows ("Events: 96,
/// peak 24 in one day").
public struct ConsoleChart: FlowPart {
  public let content: [any Flow]

  /// `peakLabel` writes the scale's words at the plot's top from the tallest bar's value; the scale's middle line is
  /// half that value. Without it, or where no bar is above zero, the chart writes no scale.
  public init(
    ariaLabel: Words, peakLabel: ((Int) -> Words)? = nil, empty: String? = nil, axis: Axis,
    bars: [Bar], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.check(ariaLabel, named: "ConsoleChart ariaLabel")
    let hidden = ARIA(hidden: true, fileID: fileID, line: line)
    let peak = bars.map(\.value).max() ?? 0
    var inside: [any Flow] = []
    if let peakLabel, peak > 0 {
      let peakWords = peakLabel(peak)
      site.check(peakWords, named: "ConsoleChart peakLabel")
      inside += [
        Self.grid(site),
        Span(
          class: [Kit.chartScale], aria: hidden, children: [peakWords], fileID: fileID,
          line: line),
        Span(
          class: [Kit.chartScale], aria: hidden,
          dataset: [DataAttribute(name: "at", value: "half", fileID: fileID, line: line)],
          children: [Self.half(of: peak)], fileID: fileID, line: line),
      ]
    }
    inside += site.optionalP(Kit.chartEmpty, words: empty)
    let layout = Layout(count: bars.count, peak: peak)
    // preserveAspectRatio none: the bars stretch to the plot's box, as the grid's lines do
    inside.append(
      SVG(
        viewBox: ViewBox(minX: 0, minY: 0, width: Layout.width, height: Layout.height),
        preserveAspectRatio: .noAlignment, height: .number(Layout.height),
        class: [Kit.chartSVG],
        children: bars.enumerated().map { place, bar in
          let height = layout.height(of: bar.value)
          return G(
            class: [Kit.chartBar],
            children: [
              SVGTitle(text: bar.title, fileID: bar.site.fileID, line: bar.site.line),
              Rect(
                x: layout.x(of: place), y: Layout.height - height, width: layout.barWidth,
                height: height, class: [Kit.chartMark], fileID: bar.site.fileID,
                line: bar.site.line),
            ], fileID: bar.site.fileID, line: bar.site.line)
        }, fileID: fileID, line: line))
    content = [
      Figure(
        class: [Kit.chart], aria: ARIA(label: ariaLabel, fileID: fileID, line: line),
        children: [
          Div(class: [Kit.chartPlot], children: inside, fileID: fileID, line: line),
          Div(
            class: [Kit.chartAxis], aria: hidden,
            children: [
              Span(children: [axis.start], fileID: axis.site.fileID, line: axis.site.line),
              Span(children: [axis.end], fileID: axis.site.fileID, line: axis.site.line),
            ], fileID: fileID, line: line),
        ], fileID: fileID, line: line)
    ]
  }

  /// Half the peak in digits, `.5` where the peak is odd: the middle gridline's value.
  static func half(of peak: Int) -> Words {
    peak.isMultiple(of: 2) ? "\(peak / 2)" : "\(peak / 2).5"
  }

  /// The plot in the svg's units, stretched to the plot's box: each bar a slot of 86, or of the width shared where more
  /// than six fill it, the bar 80 of the 86 and centered in it; the tallest bar 136 high, 4 under the top gridline. A
  /// value below zero is drawn as zero.
  struct Layout {
    static let width = 600.0
    static let height = 140.0
    let slot: Double
    let peak: Int

    init(count: Int, peak: Int) {
      slot = min(86, Self.width / Double(max(count, 1)))
      self.peak = peak
    }

    var barWidth: Double { (slot * 40 / 43).rounded() }

    func x(of place: Int) -> Double {
      (Double(place) * slot + slot * 3 / 86).rounded()
    }

    func height(of value: Int) -> Double {
      guard peak > 0, value > 0 else { return 0 }
      return (Double(value) / Double(peak) * (Self.height - 4)).rounded()
    }
  }

  private static func grid(_ site: CallSite) -> SVG {
    SVG(
      class: [Kit.chartGrid], aria: ARIA(hidden: true, fileID: site.fileID, line: site.line),
      children: [
        Line(
          x1: .number(0), y1: .number(0), x2: .percent(100), y2: .number(0),
          fileID: site.fileID, line: site.line),
        Line(
          x1: .number(0), y1: .percent(50), x2: .percent(100), y2: .percent(50),
          fileID: site.fileID, line: site.line),
      ], fileID: site.fileID, line: site.line)
  }

  public struct Axis: Sendable {
    let start: Words
    let end: Words
    let site: CallSite

    public init(start: Words, end: Words, fileID: StaticString = #fileID, line: UInt = #line) {
      site = CallSite(fileID: fileID, line: line)
      site.check(start, named: "ConsoleChart.Axis start")
      site.check(end, named: "ConsoleChart.Axis end")
      self.start = start
      self.end = end
    }
  }

  public struct Bar: Sendable {
    let title: Words
    let value: Int
    let site: CallSite

    /// `title` is the bar's words when the pointer rests on it ("Oct 22: 8"); `value` its count.
    public init(title: Words, value: Int, fileID: StaticString = #fileID, line: UInt = #line) {
      site = CallSite(fileID: fileID, line: line)
      site.check(title, named: "ConsoleChart.Bar title")
      self.title = title
      self.value = value
    }
  }
}
