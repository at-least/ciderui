// error: cannot find 'ConsoleTableRow' in scope
import CiderConsole

// A row is a record each column writes its cell of, so no list of cells can miscount the columns.
let row = ConsoleTableRow(cells: ["backup"])
