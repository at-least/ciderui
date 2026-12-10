import CiderKit
import TypedHTML

/// The frame around a page's plot: its scale, its note when empty, its axis, and the bars the page places in the
/// plot's box, which the chart draws. The scale and the axis are hidden from assistive technology, so `ariaLabel` says
/// what the chart shows ("Events: 96, peak 24 in one day").
public struct ConsoleChart: FlowPart {
  public let content: [any Flow]

  /// `empty`: the note centered on a plot with no data; nil for a plot with data.
  public init(
    ariaLabel: Words, scale: Scale? = nil, empty: String? = nil, axis: Axis, plot: Plot,
    bars: [Bar], fileID: StaticString = #fileID, line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    let ariaLabel = site.text(of: ariaLabel, named: "ConsoleChart ariaLabel")
    let hidden = ARIA(hidden: true, fileID: fileID, line: line)
    var inside: [any Flow] = []
    if let scale {
      inside += [
        Self.grid(site),
        Span(
          class: [Kit.chartScale], aria: hidden, children: [scale.peak], fileID: fileID, line: line),
        Span(
          class: [Kit.chartScale], aria: hidden,
          dataset: [DataAttribute(name: "at", value: "half", fileID: fileID, line: line)],
          children: [scale.half], fileID: fileID, line: line),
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
              Span(children: [axis.start], fileID: fileID, line: line),
              Span(children: [axis.end], fileID: fileID, line: line),
            ], fileID: fileID, line: line),
        ], fileID: fileID, line: line)
    ]
  }

  /// The grid, two lines across the plot's box at its top and its middle, a box of no viewBox, so their ends are
  /// percentages of it.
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

  /// The scale's two labels, at the plot's top and its middle.
  public struct Scale: Sendable {
    let peak: String
    let half: String

    public init(peak: Words, half: Words, fileID: StaticString = #fileID, line: UInt = #line) {
      let site = CallSite(fileID: fileID, line: line)
      self.peak = site.text(of: peak, named: "ConsoleChart.Scale peak")
      self.half = site.text(of: half, named: "ConsoleChart.Scale half")
    }
  }

  /// The axis's labels at the plot's start and end (ciderui decision 55: required).
  public struct Axis: Sendable {
    let start: String
    let end: String

    public init(start: Words, end: Words, fileID: StaticString = #fileID, line: UInt = #line) {
      let site = CallSite(fileID: fileID, line: line)
      self.start = site.text(of: start, named: "ConsoleChart.Axis start")
      self.end = site.text(of: end, named: "ConsoleChart.Axis end")
    }
  }

  /// The page's `<svg>` the bars are drawn in: its user space, its height and the page's classes; the chart stretches
  /// it to its box (`preserveAspectRatio="none"`), as its grid's lines are drawn at 0 and 50% of that box.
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

  /// One bar: its `title` the tooltip naming its value, its geometry the page's `<rect>` in the plot's user space,
  /// and the page's classes; its paint is the chart's, which console-chart.css draws.
  public struct Bar: Sendable {
    let title: String
    let x: Double
    let y: Double
    let width: Double
    let height: Double
    let rx: Double?
    let `class`: [Class]
    let site: CallSite

    public init(
      title: String, x: Double, y: Double, width: Double, height: Double, rx: Double? = nil,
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
