// error: ConsoleChart requires plot: ConsoleChart.Plot(viewBox:height:), the bars' geometry
import CiderConsole

let chart = ConsoleChart(
  ariaLabel: "Events: 0", axis: ConsoleChart.Axis(start: "Mon", end: "Sun"), bars: [])
