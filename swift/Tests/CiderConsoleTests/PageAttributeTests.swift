import Testing
import TypedHTML

@testable import CiderConsole
@testable import examples

@Test func aRowWrittenAloneIsTheTablesRow() {
  let table = jobsTable()
  #expect(table.render().contains(table.row(jobs[1]).render()))
}
