// error: extra argument 'children' in call
import CiderConsole
import TypedHTML

let plot = ConsoleChart.Plot(
  viewBox: ViewBox(minX: 0, minY: 0, width: 1, height: 1), height: .number(1), children: [])
