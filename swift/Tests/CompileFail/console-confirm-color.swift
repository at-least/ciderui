// error: a go-ahead that destroys is destructive: true, written data-confirm-color="error", the one color the dialog's button takes
import CiderConsole

let ask = ConsoleConfirm(action: "Delete", color: .error)
