import CiderKit
@_spi(Raw) import TypedHTML

/// The frame around a page's plot: its scale, its note when empty, its axis, and the bars the page places in the
/// plot's box, which the chart draws. The scale and the axis are hidden from assistive technology, so `ariaLabel` says
/// what the chart shows ("Events: 96, peak 24 in one day").
public struct ConsoleChart: FlowPart {
  public let content: [any Flow]

  /// `empty`: the note centered on a plot with no data; nil for a plot with data.
  public init(
    ariaLabel: String, scale: ConsoleChartScale? = nil, empty: String? = nil,
    axis: ConsoleChartAxis,
    plot: ConsoleChartPlot, bars: [ConsoleChartBar], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(ariaLabel, "ConsoleChart ariaLabel", "what the chart shows, in words")
    let hidden = ARIA(hidden: true, fileID: fileID, line: line)
    var inside: [any Flow] = []
    if let scale {
      inside += [
        Raw(
          reason:
            "the chart's grid, whose lines end at 100% and 50%, which TypedHTML's Line cannot write",
          html: Kit.chartGridMarkup, fileID: fileID, line: line),
        Span(
          class: [Kit.chartScale], aria: hidden, children: [Text(scale.peak)], fileID: fileID,
          line: line),
        Span(
          class: [Kit.chartScale], aria: hidden,
          dataset: [DataAttribute(name: "at", value: "half", fileID: fileID, line: line)],
          children: [Text(scale.half)], fileID: fileID, line: line),
      ]
    }
    inside += site.optionalP(Kit.chartEmpty, empty)
    let svg = SVG(
      viewBox: plot.viewBox, height: plot.height, class: [Kit.chartSVG] + plot.class,
      children: bars.map { bar in
        G(
          class: [Kit.chartBar],
          children: [
            SVGTitle(text: bar.title, fileID: bar.site.fileID, line: bar.site.line),
            Rect(
              x: bar.x, y: bar.y, width: bar.width, height: bar.height, rx: bar.rx,
              class: [Kit.chartMark] + bar.class, fileID: bar.site.fileID, line: bar.site.line),
          ], fileID: bar.site.fileID, line: bar.site.line)
      }, fileID: plot.site.fileID, line: plot.site.line
    ).render()
    // preserveAspectRatio="none": the bars and the grid stretch to the plot's box together
    inside.append(
      Raw(
        reason:
          "the plot's preserveAspectRatio, an attribute TypedHTML's SVG does not type and attributes: refuses for its capitals",
        html: "<svg preserveAspectRatio=\"none\"" + svg.dropFirst("<svg".count), fileID: fileID,
        line: line))
    content = [
      Figure(
        class: [Kit.chart], aria: ARIA(label: ariaLabel, fileID: fileID, line: line),
        children: [
          Div(class: [Kit.chartPlot], children: inside, fileID: fileID, line: line),
          Div(
            class: [Kit.chartAxis], aria: hidden,
            children: [
              Span(children: [Text(axis.start)], fileID: fileID, line: line),
              Span(children: [Text(axis.end)], fileID: fileID, line: line),
            ], fileID: fileID, line: line),
        ], fileID: fileID, line: line)
    ]
  }
}

/// The scale's two labels, at the plot's top and its middle.
public struct ConsoleChartScale: Sendable {
  let peak: String
  let half: String

  public init(peak: String, half: String, fileID: StaticString = #fileID, line: UInt = #line) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(peak, "ConsoleChartScale peak", "the label at the plot's top")
    site.requireWords(half, "ConsoleChartScale half", "the label at the plot's middle")
    self.peak = peak
    self.half = half
  }
}

/// The axis's labels at the plot's start and end (ciderui decision 55: required).
public struct ConsoleChartAxis: Sendable {
  let start: String
  let end: String

  public init(start: String, end: String, fileID: StaticString = #fileID, line: UInt = #line) {
    let site = CallSite(fileID: fileID, line: line)
    site.requireWords(start, "ConsoleChartAxis start", "the label at the plot's start")
    site.requireWords(end, "ConsoleChartAxis end", "the label at the plot's end")
    self.start = start
    self.end = end
  }
}

/// The page's `<svg>` the bars are drawn in: its user space, its height and the page's classes; the chart stretches it
/// to its box (`preserveAspectRatio="none"`), as its grid's lines are drawn at 0 and 50% of that box.
public struct ConsoleChartPlot: Sendable {
  let viewBox: ViewBox
  let height: SVGLength
  let `class`: [Class]
  let site: CallSite

  public init(
    viewBox: ViewBox, height: SVGLength, class: [Class] = [], fileID: StaticString = #fileID,
    line: UInt = #line
  ) {
    let site = CallSite(fileID: fileID, line: line)
    site.requirePageClasses(`class`, "ConsoleChartPlot")
    self.viewBox = viewBox
    self.height = height
    self.class = `class`
    self.site = site
  }
}

/// One bar: its `title` the tooltip naming its value, its geometry the page's `<rect>` in the plot's user space, and
/// the page's classes; its paint is the chart's, which console-chart.css draws.
public struct ConsoleChartBar: Sendable {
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
    site.requirePageClasses(`class`, "ConsoleChartBar")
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
