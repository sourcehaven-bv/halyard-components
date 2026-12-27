import Halyard
import HalyardUI
import SwiftUI

/// agenda@1 (vocabulary 11.16): a page that reads as a day. The lead is its
/// opening; groups follow in page order in one column, kept apart by space.
struct AgendaLens: View {
    let item: LensItem<Components.AgendaV1>
    let lead: [Block]
    @Environment(\.accessibilityReduceMotion) private var reduceMotion

    /// The widest line of text that reads well.
    private let measure: CGFloat = 660

    var body: some View {
        let asides = item.root.children.filter { isKind($0.markup, Components.AsideV1.typeName) }
        let main = item.root.children.filter { !isKind($0.markup, Components.AsideV1.typeName) }
        ScrollView {
            ViewThatFits(in: .horizontal) {
                if !asides.isEmpty {
                    HStack(alignment: .top, spacing: 56) {
                        column(main, opening: true).frame(minWidth: 480, maxWidth: measure)
                        VStack(alignment: .leading, spacing: 32) { ForEach(asides, id: \.markup!.id) { side($0) } }.frame(width: 280)
                    }
                }
                VStack(alignment: .leading, spacing: 32) {
                    column(main, opening: true)
                    ForEach(asides, id: \.markup!.id) { side($0) }
                }
                .frame(maxWidth: measure)
            }
            .padding(.horizontal, 20)
            .padding(.vertical, 12)
            .frame(maxWidth: .infinity, alignment: .leading)
            .animation(reduceMotion ? nil : .smooth(duration: 0.35), value: item.page)
        }
        .environment(\.recordRole, .agenda)
        #if os(iOS)
        .modifier(NamedByContact(item: item))
        #endif
    }

    /// A side column. Its label is not drawn, but it names the column for assistive technology.
    @ViewBuilder private func side(_ node: TreeNode) -> some View {
        if let label = node.markup?.label, !label.isEmpty {
            column(node.children).accessibilityElement(children: .contain).accessibilityLabel(Text(verbatim: label))
        } else {
            column(node.children)
        }
    }

    private func column(_ nodes: [TreeNode], opening: Bool = false) -> some View {
        VStack(alignment: .leading, spacing: 32) {
            if opening, !lead.isEmpty {
                VStack(alignment: .leading, spacing: 8) { ForEach(lead) { item.view(for: $0) } }
                    .font(.system(.title2, design: .serif))
                    .environment(\.viewText, true)
            }
            ForEach(nodes, id: \.agendaID) { node in
                if let b = node.block {
                    item.view(for: b)
                } else if isPageForm(node), let m = node.markup {
                    AgendaForm(item: item, markup: m, node: node, above: "")
                } else if let m = node.markup {
                    VStack(alignment: .leading, spacing: 4) {
                        if !(m.name ?? "").isEmpty {
                            GroupHeading(item: item, markup: m, shown: blocks(node).count).font(.headline).accessibilityAddTraits(.isHeader)
                                .padding(.bottom, 2)
                        }
                        ForEach(node.children, id: \.agendaID) { child in
                            if let b = child.block {
                                item.view(for: b)
                            } else if let form = child.markup {
                                AgendaForm(item: item, markup: form, node: child, above: m.name ?? "")
                            }
                        }
                    }
                    .environment(\.agendaSlots, slots(node))
                    .reviewTarget(m.id)
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
    }

    /// What stands before the labels of a group, so its labels line up.
    private func slots(_ node: TreeNode) -> AgendaSlots {
        let rows = node.children.compactMap(\.block).filter { $0.type == Components.RecordV1.typeName }
        return AgendaSlots(
            time: rows.contains { agendaTime(Components.RecordV1.decode($0.props)?.span) != nil },
            lead: rows.contains { decorFace($0) != nil || !decorIcon($0.decor).isEmpty || recordCheck($0, item.blockActions($0.id)) != nil })
    }
}

#if os(iOS)
/// A page that opens with the contact it is named after shows that name once,
/// as Contacts does: the large title stays away.
private struct NamedByContact: ViewModifier {
    let item: LensItem<Components.AgendaV1>

    func body(content: Content) -> some View {
        let first = allBlocks(item.root).first
        if let first, first.type == Components.ContactV1.typeName, first.name == item.page.title {
            content.navigationBarTitleDisplayMode(.inline)
        } else {
            content
        }
    }
}
#endif

/// The columns before the labels of an agenda group.
struct AgendaSlots: Equatable {
    var time = false
    var lead = false
}

extension EnvironmentValues {
    @Entry var agendaSlots = AgendaSlots()
}

/// The start of a span with a time of day, or nil.
func agendaTime(_ span: Components.Span?) -> Date? {
    guard let span, validSpan(span), span.start.count > 10 else { return nil }
    return strictInstant(span.start)
}

/// A form inside an agenda. A form of one text input with a placeholder and
/// only choices beside it stands on one line, behind a plus that sends it
/// (vocabulary 11.16). A label that repeats the group's is not drawn.
struct AgendaForm<P>: View {
    let item: LensItem<P>
    let markup: Markup
    let node: TreeNode
    let above: String

    var body: some View {
        let inputs = allBlocks(node)
        if let send = lineAction(item, node) {
            HStack(spacing: 12) {
                Button { item.perform(send, subject: markup.id) } label: {
                    Label { Text(verbatim: send.label) } icon: { Image(systemName: "plus").fontWeight(.medium) }
                        .labelStyle(.iconOnly)
                        .frame(width: 32, height: 32)
                        .contentShape(.circle)
                }
                .buttonStyle(.borderless)
                ForEach(inputs) { b in
                    item.content(for: isChoice(b) ? b : prompted(b)).labelsHidden().fixedSize(horizontal: isChoice(b), vertical: false)
                        .accessibilityLabel(Text(verbatim: b.name ?? ""))
                }
            }
            .textFieldStyle(.plain)
            .frame(minHeight: 44)
            .accessibilityElement(children: .contain)
            .accessibilityLabel(Text(verbatim: markup.name ?? ""))
        } else {
            VStack(alignment: .leading, spacing: 8) {
                if let name = markup.name, name != above { Text(verbatim: name).font(.headline).accessibilityAddTraits(.isHeader) }
                ForEach(inputs) { b in item.content(for: b).fontDesign(b.props?["input"]?.stringValue == "longtext" ? .serif : nil) }
                FormButtons(item: item, form: markup.id)
            }
        }
    }

}

/// The text input of a one-line form as the client draws it without a label
/// above: the placeholder takes the place of the label inside the field.
private func prompted(_ b: Block) -> Block {
    var b = b
    b.label = b.props?["placeholder"]?.stringValue
    b.props?["placeholder"] = nil
    b.props?["required"] = nil
    return b
}

private func isChoice(_ b: Block) -> Bool { b.props?["input"]?.stringValue == "choice" }

/// The action of a form that is drawn on one line, or nil for another form.
@MainActor func lineAction<P>(_ item: LensItem<P>, _ form: TreeNode) -> Action? {
    guard let id = form.markup?.id else { return nil }
    let inputs = formInputs(form)
    let texts = inputs.filter { $0.type == "text" }
    let actions = item.buttonActions(id)
    guard actions.count == 1, actions[0].kind == "submit", texts.count == 1,
        !texts[0].props.placeholder.isEmpty,
        inputs.count == allBlocks(form).count, inputs.allSatisfy({ $0.type == "text" || $0.type == "choice" })
    else { return nil }
    return actions[0]
}

private extension TreeNode {
    var agendaID: ID? { block?.id ?? markup?.id }
}

/// One record of an agenda: time, box, face, then the label over one line of
/// fields that wraps. With very large text the time stands above the label.
struct AgendaRow: View {
    @Environment(\.dynamicTypeSize) private var type
    @ScaledMetric(relativeTo: .subheadline) private var timeWidth: CGFloat = 48
    @ScaledMetric private var leadWidth: CGFloat = 32
    /// The height of the first line, on which the box, the face and the time are centred.
    @ScaledMetric private var lineHeight: CGFloat = 22
    @Environment(\.agendaSlots) private var slots
    let item: BlockItem<Components.RecordV1>
    let decor: RecordDecor

    var body: some View {
        let p = item.props
        let large = type.isAccessibilitySize
        let opens = item.actions.contains { $0.kind == "open" && !($0.to ?? "").isEmpty }
        HStack(alignment: .top, spacing: 12) {
            let check = recordCheck(item.block, item.actions)
            if !large, slots.time || agendaTime(p.span) != nil { ZStack(alignment: .leading) { Color.clear.frame(height: 1); time }.frame(width: timeWidth, height: large ? nil : lineHeight) }
            if check != nil { item.checkBox().frame(width: leadWidth, height: lineHeight) }
            if decor.face != nil {
                Face(decor.face).frame(height: lineHeight)
            } else if check == nil, let s = symbol(decorIcon(item.block.decor)) {
                Image(systemName: s).foregroundStyle(.secondary).frame(width: leadWidth, height: lineHeight).accessibilityHidden(true)
            } else if check == nil, slots.lead {
                Color.clear.frame(width: leadWidth, height: 1)
            }
            Thumb(path: decor.thumb)
            VStack(alignment: .leading, spacing: 2) {
                if large { time }
                HStack(spacing: 6) {
                    if decor.tone != "neutral" { ToneDot(tone: decor.tone) }
                    NameText(item.name).fixedSize(horizontal: false, vertical: true)
                        .strikethrough(check?.on ?? false).foregroundStyle(check?.on ?? false ? .secondary : .primary)
                }
                if !p.text.isEmpty { Text(verbatim: p.text).font(.subheadline).foregroundStyle(.secondary) }
                // The box shows the field it changes.
                let boxed = check.flatMap { $0.action.props?["check"]?.objectValue?["field"]?.stringValue }
                let fields = p.fields.filter { !$0.value.isEmpty && ($0.field.isEmpty || $0.field != boxed) }
                if !fields.isEmpty {
                    Wrap {
                        ForEach(Array(fields.enumerated()), id: \.offset) { _, f in
                            // In large text a value that does not fit beside its label goes below it.
                            ViewThatFits(in: .horizontal) {
                                HStack(spacing: 4) {
                                    if !f.label.isEmpty { Text(verbatim: f.label) }
                                    FieldValue(item: item, field: f, chip: false, look: fieldLook(looks: decor.looks, links: p.fieldLinks, tags: p.fieldTags, field: f.field))
                                }
                                VStack(alignment: .leading, spacing: 0) {
                                    if !f.label.isEmpty { Text(verbatim: f.label) }
                                    FieldValue(item: item, field: f, chip: false, look: fieldLook(looks: decor.looks, links: p.fieldLinks, tags: p.fieldTags, field: f.field))
                                }
                            }
                        }
                    }
                    .font(.subheadline)
                    .foregroundStyle(.secondary)
                }
            }
            // Not a spacer: it would share the width with the text, which then wraps too early.
            .frame(maxWidth: .infinity, alignment: .leading)
        }
        // The client centres the control of a row that opens a page, and puts any other at the first line.
        .padding(EdgeInsets(top: opens ? 7 : 4, leading: 0, bottom: opens ? 7 : 10, trailing: 0))
        .frame(minHeight: 44, alignment: opens ? .center : .top)
    }

    @ViewBuilder private var time: some View {
        if let at = agendaTime(item.props.span) {
            Text(at, style: .time).font(.subheadline.monospacedDigit()).foregroundStyle(.secondary)
        }
    }
}
