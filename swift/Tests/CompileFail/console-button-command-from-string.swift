// error: a command is a ConsoleButton.Command, HTML's keyword: .command(.showModal, for: id), .close or .requestClose, or .custom("--name") for the page's script
import CiderConsole

let button = ConsoleButton(label: "Delete", action: .command("show-modal", for: "confirm"))
