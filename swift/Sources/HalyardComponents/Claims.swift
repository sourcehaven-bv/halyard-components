import Halyard
import HalyardUI

// Page actions a lens draws itself (core Renderers.lens claims), so the
// toolbar leaves them out and they do not show twice: the calendar's
// period links and the timeline's previous and next period steps. The
// ids match what the lens draws; a page that fails its shape check is
// drawn as the outline and claims nothing.

/// The ids of the page actions the lens of page draws itself.
func claimedActions(_ lens: String, _ page: Page) -> Set<ID> {
    guard page.lens == lens, let r = try? Resolver(page), checkLens(page, r.root, lens) == nil else { return [] }
    let actions = r.pageActions()
    switch lens {
    case "halyard-components.calendar@1":
        return Set(calendarSteps(actions, page, pageForms(page, r.root)).map(\.id))
    case "halyard-components.timeline@1":
        let forms = pageForms(page, r.root)
        guard let p = PeriodControls(page: page, forms: forms, pageActions: actions) else { return [] }
        return Set([p.previous?.id, p.next?.id].compactMap { $0 })
    default:
        return []
    }
}

/// Keep unrelated same-page actions in the regular toolbar.
func calendarSteps(_ actions: [Action], _ page: Page, _ forms: [PageForm]) -> [Action] {
    actions.filter { $0.scope.level == "page" && isPeriodStep($0, page, forms) }
}
