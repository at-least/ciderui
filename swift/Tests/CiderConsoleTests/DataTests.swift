import Testing

@testable import CiderConsole

@Test func aChartsHalfIsThePeaksHalfInDigits() {
  #expect(ConsoleChart.half(of: 24) == "12")
  #expect(ConsoleChart.half(of: 25) == "12.5")
  #expect(ConsoleChart.half(of: 1) == "0.5")
}

@Test func aChartsBarsShareThePlotOnceMoreThanSixWouldOverflowIt() {
  for count in [1, 6, 7, 30, 365] {
    let layout = ConsoleChart.Layout(count: count, peak: 1)
    let end = layout.x(of: count - 1) + layout.barWidth
    #expect(end <= ConsoleChart.Layout.width, "\(count) bars end at \(end)")
    #expect(layout.x(of: 1) > layout.x(of: 0) || count == 1, "\(count) bars")
  }
  let six = ConsoleChart.Layout(count: 6, peak: 1)
  #expect([six.x(of: 0), six.x(of: 1), six.barWidth] == [3, 89, 80])
}
