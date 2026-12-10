import CiderKit
import TypedHTML

/// The scale and the axis are hidden from assistive technology, so `ariaLabel` says what the chart shows ("Events: 96,
/// peak 24 in one day").
public struct ConsoleChart: FlowPart {
  public let content: [any Flow]

  public init(
    ariaLabel: Words, scale: Scale? = nil, empty: String? = nil, axis: Axis, plot: Plot,
    bars: [Bar], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let hidden = ARIA(hidden: true, fileID: fileID, line: line)
    var inside: [any Flow] = []
    if let scale {
      inside += [
        Self.grid(site),
        Span(
          class: [Kit.chartScale], aria: hidden, children: [scale.peak],
          fileID: scale.site.fileID, line: scale.site.line),
        Span(
          class: [Kit.chartScale], aria: hidden,
          dataset: [DataAttribute(name: "at", value: "half", fileID: fileID, line: line)],
          children: [scale.half], fileID: scale.site.fileID, line: scale.site.line),
      ]
    }
    inside += site.optionalP(Kit.chartEmpty, empty)
    // preserveAspectRatio none: the bars stretch to the plot's box, as the grid's lines do
    inside.append(
      SVG(
        viewBox: plot.viewBox, preserveAspectRatio: .noAlignment, height: plot.height,
        class: [Kit.chartSVG] + plot.class,
        children: bars.map { bar in
          G(
            class: [Kit.chartBar],
            children: [
              SVGTitle(text: bar.title, fileID: bar.site.fileID, line: bar.site.line),
              Rect(
                x: bar.x, y: bar.y, width: bar.width, height: bar.height, rx: bar.rx,
                class: [Kit.chartMark] + bar.class, fileID: bar.site.fileID, line: bar.site.line),
            ], fileID: bar.site.fileID, line: bar.site.line)
        }, fileID: plot.site.fileID, line: plot.site.line))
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

  public struct Scale: Sendable {
    let peak: Words
    let half: Words
    let site: CallSite

    public init(peak: Words, half: Words, fileID: StaticString = #fileID, line: UInt = #line) {
      self.peak = peak
      self.half = half
      site = CallSite(fileID: fileID, line: line)
    }
  }

  public struct Axis: Sendable {
    let start: Words
    let end: Words
    let site: CallSite

    public init(start: Words, end: Words, fileID: StaticString = #fileID, line: UInt = #line) {
      self.start = start
      self.end = end
      site = CallSite(fileID: fileID, line: line)
    }
  }

  public struct Plot: Sendable {
    let viewBox: ViewBox
    let height: SVGLength
    let `class`: [Class]
    let site: CallSite

    public init(
      viewBox: ViewBox, height: SVGLength, class: [Class] = [], fileID: StaticString = #fileID,
      line: UInt = #line
    ) {
      let site = CallSite(fileID: fileID, line: line)
      site.requirePageClasses(`class`, "ConsoleChart.Plot")
      self.viewBox = viewBox
      self.height = height
      self.class = `class`
      self.site = site
    }
  }

  public struct Bar: Sendable {
    let title: Words
    let x: Double
    let y: Double
    let width: Double
    let height: Double
    let rx: Double?
    let `class`: [Class]
    let site: CallSite

    public init(
      title: Words, x: Double, y: Double, width: Double, height: Double, rx: Double? = nil,
      class: [Class] = [], fileID: StaticString = #fileID, line: UInt = #line
    ) {
      let site = CallSite(fileID: fileID, line: line)
      site.requirePageClasses(`class`, "ConsoleChart.Bar")
      self.title = title
      self.x = x
      self.y = y
      self.width = width
      self.height = height
      self.rx = rx
      self.class = `class`
      self.site = site
    }
  }
}
