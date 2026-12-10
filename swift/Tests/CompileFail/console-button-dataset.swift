// error: extra argument 'dataset' in call
import CiderConsole
import TypedHTML

let button = ConsoleButton(
  label: "Save", action: .button(), dataset: [DataAttribute(name: "variant", value: "filled")])
