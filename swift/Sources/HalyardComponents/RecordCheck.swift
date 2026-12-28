import Halyard
import HalyardUI
import SwiftUI

/// A record's check box: the action it sends and its state (vocabulary 5.6).
struct RecordCheck {
    let action: Action
    let on: Bool
}

/// The `props.check` of a block action, or nil when a client draws the
/// plain action (vocabulary 5.6).
func actionCheck(_ a: Action) -> Components.Check? {
    guard a.kind == "submit", a.scope.level == "block", (a.confirm ?? "").isEmpty, (a.form ?? "").isEmpty, a.many != true,
        let raw = a.props?["check"]?.objectValue
    else { return nil }
    let c = Components.Check(raw)
    return c.field.isEmpty || c.on.isEmpty ? nil : c
}

/// The check of a record among its applicable block actions, or nil: the
/// first one counts.
func recordCheck(_ block: Block, _ actions: [Action]) -> RecordCheck? {
    guard block.type == recordType else { return nil }
    for a in actions {
        guard let c = actionCheck(a) else { continue }
        let f = Components.RecordV1.decode(block.props)?.fields.first { $0.field == c.field }
        return f.map { RecordCheck(action: a, on: $0.value == c.on) }
    }
    return nil
}

/// The values of a check submit: the wanted state.
func checkValues(_ done: Bool) -> [String: JSONValue] { ["done": .string(done ? "true" : "false")] }

/// The check box of a record (vocabulary 5.6): a check box on macOS, a
/// round one on iOS. It shows the wanted state at once. Any outcome but
/// `stored` shows the page's state again; a stored one keeps the new state
/// until the record changes, or for a few seconds when it does not.
struct CheckBox: View {
    @Environment(\.halyardAccent) private var accent
    @Environment(\.halyardStrings) private var strings
    let block: Block
    let check: RecordCheck
    let send: (Action, [String: JSONValue]) async -> Outcome?
    @State private var wanted: Bool?
    @State private var waiting = false
    /// Whether the record changed since the click.
    @State private var changed = false

    var body: some View {
        let on = wanted ?? check.on
        box(on)
            .accessibilityLabel(Text(verbatim: strings.itemName(block.name)))
            .help(Text(verbatim: check.action.label))
            .onChange(of: block) {
                changed = true
                if !waiting { wanted = nil }
            }
    }

    @ViewBuilder private func box(_ on: Bool) -> some View {
        #if os(macOS)
        Toggle(isOn: Binding(get: { on }, set: { set($0) })) { EmptyView() }
            .toggleStyle(.checkbox).labelsHidden()
        #else
        Button { set(!on) } label: {
            Image(systemName: on ? "checkmark.circle.fill" : "circle")
                .contentTransition(.symbolEffect(.replace))
                .font(.title3)
                .foregroundStyle(on ? accent : .secondary)
                .frame(minWidth: 32, minHeight: 32)
                .contentShape(Rectangle().inset(by: -6))
        }
        .buttonStyle(.plain)
        .accessibilityValue(Text(verbatim: on ? strings(.stepDone) : ""))
        .accessibilityAddTraits(.isToggle)
        .sensoryFeedback(.success, trigger: on) { _, now in now && wanted != nil }
        #endif
    }

    private func set(_ done: Bool) {
        guard !waiting else { return }
        wanted = done
        changed = false
        waiting = true
        Task { @MainActor in
            let out = await send(check.action, checkValues(done))
            waiting = false
            guard out?.outcome == "stored", !changed else {
                wanted = nil
                return
            }
            try? await Task.sleep(for: .seconds(3))
            if !waiting { wanted = nil }
        }
    }
}

extension BlockItem {
    /// The check box of this record, or nothing.
    @ViewBuilder func checkBox() -> some View {
        if let c = recordCheck(block, actions) { CheckBox(block: block, check: c) { a, v in await submit(a, values: v) } }
    }
}

extension LensItem {
    /// The check box of a record on the page, or nothing.
    @ViewBuilder func checkBox(_ b: Block) -> some View {
        if let c = recordCheck(b, blockActions(b.id)) {
            CheckBox(block: b, check: c) { a, v in await submit(a, subject: b.id, values: v) }
        }
    }

    /// The actions a record's menu lists: all but the one drawn as its check box.
    func menuActions(_ b: Block) -> [Action] {
        let all = blockActions(b.id)
        let check = recordCheck(b, all)?.action.id
        return all.filter { $0.id != check }
    }
}
