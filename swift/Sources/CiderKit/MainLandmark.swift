import TypedHTML

/// Decision 111: the page's `<main>`, which each set's skip link lands on: the page writes `id`, the skip link `href`.
package enum MainLandmark {
  static let name = "main"
  package static let id: ID = "\(name)"
  package static let href = URLValue("#" + name)
}
