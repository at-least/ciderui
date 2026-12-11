// error: ConsoleChart requires axis: ConsoleChart.Axis(start:end:), the words under the plot's ends
import CiderConsole
import TypedHTML

let chart = ConsoleChart(
  ariaLabel: "Events: 0",
  plot: ConsoleChart.Plot(
    viewBox: ViewBox(minX: 0, minY: 0, width: 1, height: 1), height: .number(1)),
  bars: [])
