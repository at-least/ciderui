// error: missing argument for parameter 'ariaLabel' in call
import CiderConsole
import TypedHTML

let chart = ConsoleChart(
  axis: ConsoleChart.Axis(start: "Mon", end: "Sun"),
  plot: ConsoleChart.Plot(
    viewBox: ViewBox(minX: 0, minY: 0, width: 1, height: 1), height: .number(1)),
  bars: [])
