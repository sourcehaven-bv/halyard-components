import Halyard
import HalyardUI
import SwiftUI

/// One timeline row: a group heading or a bar.
struct TimelineRow: Identifiable {
    let id: ID
    let label: String
    let key: String
    let tone: String
    let span: SpanRange?
    let progress: Double
    let depth: Int
    let block: Block?
    /// The plan of a bar, when valid and of the same kind as its span (vocabulary 2).
    var plan: SpanRange? = nil
    var markers: [TimelineMarker] = []
    /// The recognition colour of a bar.
    var color: Components.Swatch? = nil
}

/// A marker of a bar, read for drawing.
struct TimelineMarker: Equatable {
    /// Where it stands: the end of the day for a date, else the moment.
    let at: Date
    /// The marker's at as sent.
    let raw: String
    let label: String
    let tone: String

    /// The text for hover and assistive technology: the label and the date.
    func text(_ fallback: String) -> String { "\(label.isEmpty ? fallback : label): \(raw)" }
}

/// The number of markers a client draws per bar (vocabulary 13).
let maxMarkers = 20

/// parseInstant, refusing a date that does not exist, such as 2026-02-30.
func strictInstant(_ s: String, calendar cal: Calendar = .current) -> (date: Date, allDay: Bool)? {
    guard let i = parseInstant(s, calendar: cal) else { return nil }
    return i.allDay && isoDay(i.date, calendar: cal) != s ? nil : i
}

/// The plan of a record (vocabulary 2): nil without a valid span, when the
/// plan is not a valid span, or when one has dates and the other
/// date-times. The plan's progress is ignored.
func barPlan(_ p: Components.RecordV1, calendar cal: Calendar = .current) -> SpanRange? {
    guard let s = p.span, let span = SpanRange(s, calendar: cal), let plan = p.plan,
        strictInstant(plan.start, calendar: cal) != nil, strictInstant(plan.end, calendar: cal) != nil,
        let r = SpanRange(plan, calendar: cal), r.allDay == span.allDay
    else { return nil }
    return r
}

/// The markers a client draws: of the first 20, those whose at is a date or date-time.
func barMarkers(_ p: Components.RecordV1, calendar cal: Calendar = .current) -> [TimelineMarker] {
    p.markers.prefix(maxMarkers).compactMap { m in
        guard let i = strictInstant(m.at, calendar: cal) else { return nil }
        let at = i.allDay ? cal.date(byAdding: .day, value: 1, to: i.date) ?? i.date : i.date
        return TimelineMarker(at: at, raw: m.at, label: m.label, tone: m.tone.rawValue)
    }
}

/// The rows of a timeline page: groups with their summary span, then their bars.
func timelineRows(_ root: TreeNode, calendar cal: Calendar = .current) -> [TimelineRow] {
    var out: [TimelineRow] = []
    func walk(_ node: TreeNode, _ depth: Int) {
        for c in node.children {
            if let b = c.block {
                let p = b.type == recordType ? Components.RecordV1.decode(b.props) : nil
                let d = p == nil ? RecordDecor() : RecordDecor(b)
                out.append(TimelineRow(id: b.id, label: b.name ?? "", key: p?.key ?? "", tone: d.tone,
                    span: p?.span.flatMap { SpanRange($0, calendar: cal) }, progress: p?.span?.progress ?? -1, depth: depth, block: b,
                    plan: p.flatMap { barPlan($0, calendar: cal) }, markers: p.map { barMarkers($0, calendar: cal) } ?? [], color: d.color))
            } else if let m = c.markup {
                let g = Components.GroupV1.decode(m.props)
                out.append(TimelineRow(id: m.id, label: m.name ?? "", key: "", tone: decorTone(m.decor),
                    span: g?.span.flatMap { SpanRange($0, calendar: cal) }, progress: g?.span?.progress ?? -1, depth: depth, block: nil))
                walk(c, depth + 1)
            }
        }
    }
    walk(root, 0)
    return out
}

/// The days a timeline shows: from two days before the first span, plan
/// or marker to two days after the last.
func timelineBounds(_ rows: [TimelineRow], today: Date = ComponentsClock.now(), calendar cal: Calendar = .current) -> (start: Date, days: Int) {
    let spans = rows.compactMap(\.span) + rows.compactMap(\.plan)
    let marks = rows.flatMap { $0.markers.map(\.at) }
    let first = cal.startOfDay(for: (spans.map(\.start) + marks).min() ?? today)
    let last = (spans.map(\.end) + marks).max() ?? today
    let start = cal.date(byAdding: .day, value: -2, to: first) ?? first
    let days = (cal.dateComponents([.day], from: start, to: last).day ?? 0) + 4
    return (start, min(max(days, 14), 3660))
}

/// Keep both rulers in the same scroll view as the bars. Only the visible
/// dates are painted, even when the schedule covers several years.
struct TimelineLens: View {
    let item: LensItem<Components.TimelineV1>
    @Environment(\.halyardStrings) private var strings
    @State private var day: CGFloat = 28
    @State private var width: CGFloat = 230
    @GestureState private var adjustment: CGFloat = 0
    @State private var hovered: ID?
    @FocusState private var focused: ID?
    @Environment(\.accessibilityVoiceOverEnabled) private var voiceOver
    #if os(iOS)
    @ScaledMetric(relativeTo: .subheadline) private var rowHeight: CGFloat = 50
    #else
    private let rowHeight: CGFloat = 34
    #endif
    private let header: CGFloat = 46

    @Environment(\.timeZone) private var timeZone

    var body: some View {
        let calendar = zoneCalendar(timeZone)
        let rows = timelineRows(item.root, calendar: calendar)
        let bounds = timelineBounds(rows, calendar: calendar)
        GeometryReader { pane in
            #if os(iOS)
            let limit = max(112, pane.size.width * 0.38)
            #else
            let limit = max(130, pane.size.width * 0.55)
            #endif
            let base = min(width, limit)
            let ruler = min(max(base + adjustment, 130), limit)
            let today = calendar.dateComponents([.day], from: bounds.start, to: ComponentsClock.now()).day ?? 0
            let focus = (0..<bounds.days).contains(today) ? today : 0
            let start = max(0, CGFloat(focus) * day - (pane.size.width - ruler) / 2)
            let size = CGSize(width: max(pane.size.width, ruler + CGFloat(bounds.days) * day),
                              height: max(pane.size.height, header + CGFloat(rows.count) * rowHeight))
            ScrollViewReader { reader in
                ScrollView([.horizontal, .vertical]) {
                    GeometryReader { content in
                        let frame = content.frame(in: .scrollView)
                        let x = -frame.minX
                        let y = -frame.minY
                        let visible = max(0, pane.size.width - ruler)
                        ZStack(alignment: .topLeading) {
                            TimelineDates(origin: bounds.start, day: day, scroll: x, header: false)
                                .frame(width: visible, height: pane.size.height)
                                .offset(x: ruler + x, y: y)
                                .allowsHitTesting(false)
                            LazyVStack(alignment: .leading, spacing: 0) {
                                ForEach(rows) { row in
                                    BarTrack(item: item, row: row, origin: bounds.start, dayWidth: day)
                                        .reviewTarget(row.id)
                                        .frame(width: size.width - ruler, height: rowHeight, alignment: .leading)
                                }
                            }
                            .padding(.leading, ruler).padding(.top, header)
                            if size.width < 16_000 && size.height < 16_000 {
                                Arrows(links: (item.page.links ?? []).filter { $0.kind == "halyard-components.depends@1" },
                                       rows: rows, origin: bounds.start, dayWidth: day, rowHeight: rowHeight)
                                    .padding(.leading, ruler).padding(.top, header - 30)
                                    .allowsHitTesting(false)
                            }
                            LazyVStack(spacing: 0) {
                                ForEach(rows) { row in
                                    label(row).reviewTarget(row.id)
                                }
                            }
                            .padding(.top, header)
                            .frame(width: ruler, height: size.height, alignment: .top)
                            .background(.background)
                            .offset(x: x)
                            HStack(spacing: 0) {
                                Text(verbatim: strings(.name)).font(.subheadline.weight(.semibold))
                                    .foregroundStyle(.secondary).padding(.leading, 14)
                                    .frame(width: ruler, alignment: .leading)
                                TimelineDates(origin: bounds.start, day: day, scroll: x, header: true)
                                    .frame(width: visible).clipped()
                            }
                            .frame(height: header)
                            .background(.background)
                            .overlay(alignment: .bottom) { Divider() }
                            .offset(x: x, y: y)
                            #if os(iOS)
                            Rectangle().fill(.separator).frame(width: 1, height: pane.size.height)
                                .offset(x: ruler + x, y: y)
                            #else
                            separator(height: pane.size.height, base: base, limit: limit)
                                .offset(x: ruler + x - 4, y: y)
                            #endif
                            Color.clear.frame(width: 1, height: 1).id("initialDate")
                                .padding(.leading, start)
                                .allowsHitTesting(false)
                        }
                        .frame(width: size.width, height: size.height, alignment: .topLeading)
                    }
                    .frame(width: size.width, height: size.height)
                }
                #if os(iOS)
                .contentMargins(.bottom, 96, for: .scrollContent)
                #endif
                .onAppear {
                    if start > 0 { reader.scrollTo("initialDate", anchor: .topLeading) }
                }
            }
        }
        .clipped()
        #if os(iOS)
        .ignoresSafeArea(.container, edges: .bottom)
        #endif
        .safeAreaInset(edge: .top) { Notices(problems: item.problems, warnings: item.warnings) }
        .toolbar {
            ToolbarItemGroup { zoom }
        }
    }

    @ViewBuilder private var zoom: some View {
        Button { day = max(6, day / 1.5) } label: {
            Label(strings(.zoomOut), systemImage: "minus.magnifyingglass")
        }.disabled(day <= 6).help(strings(.zoomOut))
        Button { day = min(80, day * 1.5) } label: {
            Label(strings(.zoomIn), systemImage: "plus.magnifyingglass")
        }.disabled(day >= 80).help(strings(.zoomIn))
    }

    #if os(macOS)
    private func separator(height: CGFloat, base: CGFloat, limit: CGFloat) -> some View {
        Rectangle().fill(.separator).frame(width: 1, height: height).frame(width: 8)
            .contentShape(Rectangle())
            .onHover { inside in
                if inside { NSCursor.resizeLeftRight.push() } else { NSCursor.pop() }
            }
            .gesture(DragGesture(coordinateSpace: .global)
                .updating($adjustment) { value, state, _ in state = value.translation.width }
                .onEnded { value in width = min(max(base + value.translation.width, 130), limit) })
            .accessibilityLabel(strings(.name))
            .accessibilityAdjustableAction { direction in
                width = min(max(base + (direction == .increment ? 12 : -12), 130), limit)
            }
    }

    #endif

    private func label(_ row: TimelineRow) -> some View {
        let actions = row.block.map { item.blockActions($0.id) } ?? item.markupActions(row.id)
        let group = row.block == nil
        return HStack(spacing: 5) {
            KeyText(key: row.key)
            Text(verbatim: row.label).font(.subheadline.weight(group ? .semibold : .regular))
                #if os(iOS)
                .lineLimit(2)
                #else
                .lineLimit(1).help(Text(verbatim: row.label))
                #endif
            Spacer(minLength: 0)
            #if os(macOS)
            if !actions.isEmpty {
                ActionMenu(actions: actions, subject: row.id)
                    .focused($focused, equals: row.id)
                    .opacity(voiceOver || hovered == row.id || focused == row.id ? 1 : 0)
            }
            #endif
        }
        .padding(.leading, 14 + CGFloat(row.depth) * 14)
        .padding(.trailing, 6)
        .frame(height: rowHeight)
        .contentShape(Rectangle())
        #if os(macOS)
        .onHover { inside in
            if inside { hovered = row.id } else if hovered == row.id { hovered = nil }
        }
        #else
        .accessibilityActions { ActionItems(actions: actions) { item.perform($0, subject: row.id) } }
        #endif
        .onTapGesture { if let b = row.block, let a = item.primaryAction(b.id) { item.perform(a, subject: b.id) } }
        .contextMenu { ActionItems(actions: actions) { item.perform($0, subject: row.id) } }
    }
}

private struct TimelineDates: View {
    @Environment(\.timeZone) private var timeZone
    let origin: Date
    let day: CGFloat
    let scroll: CGFloat
    let header: Bool

    var body: some View {
        Canvas { context, size in
            let calendar = zoneCalendar(timeZone)
            let first = Int(floor(scroll / day))
            let today = ComponentsClock.now()
            for index in first...first + Int(ceil(size.width / day)) {
                guard let date = calendar.date(byAdding: .day, value: index, to: origin) else { continue }
                let x = CGFloat(index) * day - scroll
                let current = calendar.isDate(date, inSameDayAs: today)
                let start = calendar.component(.day, from: date) == 1
                let tick = day >= 20 || calendar.component(.weekday, from: date) == calendar.firstWeekday
                if header {
                    if start || index == first {
                        let text = context.resolve(Text(date, format: inZone(.dateTime.month(.abbreviated).year(), calendar)).font(.caption.weight(.semibold)))
                        let left = max(0, x) + 6
                        if let end = calendar.dateInterval(of: .month, for: date)?.end,
                           let remaining = calendar.dateComponents([.day], from: date, to: end).day,
                           left + text.measure(in: size).width <= min(size.width, x + CGFloat(remaining) * day) {
                            context.draw(text, at: CGPoint(x: left, y: 12), anchor: .leading)
                        }
                    }
                    if tick {
                        context.draw(Text(date, format: inZone(.dateTime.day(), calendar)).font(.caption)
                            .foregroundColor(current ? .red : .secondary), at: CGPoint(x: x + day / 2, y: 30))
                    }
                    if current {
                        context.fill(Path(ellipseIn: CGRect(x: x + day / 2 - 3, y: size.height - 6, width: 6, height: 6)), with: .color(.red))
                    }
                } else {
                    if calendar.isDateInWeekend(date) {
                        context.fill(Path(CGRect(x: x, y: 0, width: day, height: size.height)), with: .color(.secondary.opacity(0.055)))
                    }
                    if tick || start {
                        context.fill(Path(CGRect(x: x, y: 0, width: 1, height: size.height)), with: .color(.secondary.opacity(start ? 0.24 : 0.11)))
                    }
                    if current {
                        context.fill(Path(CGRect(x: x + day / 2 - 0.5, y: 0, width: 1, height: size.height)), with: .color(.red.opacity(0.72)))
                    }
                }
            }
        }
    }
}

/// x position of a moment on the axis.
func xPosition(_ d: Date, origin: Date, dayWidth: CGFloat) -> CGFloat {
    CGFloat(d.timeIntervalSince(origin) / 86400) * dayWidth
}

/// One bar on its row, draggable when the bar has drag actions.
struct BarTrack: View {
    @Environment(\.timeZone) private var timeZone
    @Environment(\.halyardAccent) private var accent
    let item: LensItem<Components.TimelineV1>
    let row: TimelineRow
    let origin: Date
    let dayWidth: CGFloat
    @Environment(\.halyardStrings) private var strings
    @Environment(\.halyardPalette) private var palette
    @State private var offset: CGFloat = 0
    @State private var mode = "move"

    var body: some View {
        ZStack(alignment: .leading) {
            if let plan = row.plan {
                // The plan sits faint behind the bar and stays put during a drag.
                let x = xPosition(plan.start, origin: origin, dayWidth: dayWidth)
                Rectangle().fill(accent.opacity(0.14))
                    .overlay(alignment: .leading) { Rectangle().fill(accent).frame(width: 2) }
                    .overlay(alignment: .trailing) { Rectangle().fill(accent).frame(width: 2) }
                    .frame(width: max(2, xPosition(plan.end, origin: origin, dayWidth: dayWidth) - x), height: 28)
                    .offset(x: x)
                    .allowsHitTesting(false)
                    .accessibilityHidden(true)
            }
            bar
            ForEach(Array(row.markers.enumerated()), id: \.offset) { _, m in
                MarkerFlag(tone: m.tone)
                    .frame(width: 10, height: 30)
                    .offset(x: xPosition(m.at, origin: origin, dayWidth: dayWidth))
                    .help(Text(verbatim: m.text(strings(.marker))))
                    .accessibilityElement()
                    .accessibilityLabel(Text(verbatim: m.text(strings(.marker))))
            }
        }
    }

    /// The hover text of the bar: its label, the plan with the overrun in days, and the markers.
    private func tip(_ shownX: CGFloat, _ shownW: CGFloat) -> String {
        var lines = [strings.itemName(row.label)]
        if let plan = row.plan {
            let raw = (row.block.flatMap { Components.RecordV1.decode($0.props)?.plan }).map { ($0.start, $0.end) } ?? ("", "")
            lines.append(strings.planned(raw.0, raw.1))
            let before = Int(((xPosition(plan.start, origin: origin, dayWidth: dayWidth) - shownX) / dayWidth).rounded())
            let after = Int(((shownX + shownW - xPosition(plan.end, origin: origin, dayWidth: dayWidth)) / dayWidth).rounded())
            if before > 0 { lines.append(strings.startsBeforePlan(before)) }
            if after > 0 { lines.append(strings.endsAfterPlan(after)) }
        }
        lines += row.markers.map { $0.text(strings(.marker)) }
        return lines.joined(separator: "\n")
    }

    @ViewBuilder
    private var bar: some View {
        if let span = row.span {
            let x = xPosition(span.start, origin: origin, dayWidth: dayWidth)
            let w = max(6, xPosition(span.end, origin: origin, dayWidth: dayWidth) - x)
            let drags = row.block.map(dragActions) ?? [:]
            let group = row.block == nil
            let fill = barColor(tone: row.tone, color: row.color, palette, plain: group ? .neutral : .active)
            let shownX = x + (mode == "end" ? 0 : offset)
            let shownW = max(6, mode == "move" ? w : mode == "start" ? w - offset : w + offset)
            ZStack(alignment: .leading) {
                RoundedRectangle(cornerRadius: group ? 2 : 5).fill(fill.opacity(group ? 0.35 : 0.3))
                if row.progress > 0 {
                    RoundedRectangle(cornerRadius: group ? 2 : 5).fill(fill.opacity(0.8))
                        .frame(width: shownW * min(1, row.progress))
                }
                if let plan = row.plan {
                    // Overrun: the part of the bar outside the plan, as dots.
                    let pl = min(max(xPosition(plan.start, origin: origin, dayWidth: dayWidth) - shownX, 0), shownW)
                    let pr = min(max(xPosition(plan.end, origin: origin, dayWidth: dayWidth) - shownX, 0), shownW)
                    if pl > 0 { OverrunDots().frame(width: pl).offset(x: 0) }
                    if pr < shownW { OverrunDots().frame(width: shownW - pr).offset(x: pr) }
                }
                if !group, shownW > 40 {
                    HStack(spacing: 2) {
                        ToneIcon(tone: row.tone)
                        Text(verbatim: row.label).lineLimit(1)
                    }
                    .font(.caption2).padding(.horizontal, 6)
                }
            }
            .frame(width: shownW, height: group ? 10 : 22)
            .clipShape(RoundedRectangle(cornerRadius: group ? 2 : 5))
            .overlay(alignment: .leading) { handle("start", drags) }
            .overlay(alignment: .trailing) { handle("end", drags) }
            .offset(x: shownX)
            .gesture(drags["move"] == nil ? nil : drag("move", drags))
            .help(Text(verbatim: tip(shownX, shownW)))
            .accessibilityLabel(Text(verbatim: strings.itemName(row.label)))
            .accessibilityHint(Text(verbatim: tip(shownX, shownW).split(separator: "\n").dropFirst().joined(separator: ", ")))
        }
    }

    @ViewBuilder
    private func handle(_ m: String, _ drags: [String: Action]) -> some View {
        if drags[m] != nil {
            Color.clear.frame(width: 8).contentShape(Rectangle())
                #if os(macOS)
                .onHover { inside in if inside { NSCursor.resizeLeftRight.push() } else { NSCursor.pop() } }
                #endif
                .gesture(drag(m, drags))
        }
    }

    private func drag(_ m: String, _ drags: [String: Action]) -> some Gesture {
        DragGesture(minimumDistance: 3)
            .onChanged { v in
                mode = m
                offset = (v.translation.width / dayWidth).rounded() * dayWidth
            }
            .onEnded { v in
                let days = (v.translation.width / dayWidth).rounded()
                offset = 0
                mode = "move"
                guard days != 0, let span = row.span, let a = drags[m], let b = row.block else { return }
                let moved = span.moved(by: Double(days) * 86400, mode: m, calendar: zoneCalendar(timeZone))
                item.perform(a, subject: b.id, values: ["start": .string(moved.start), "end": .string(moved.end)])
            }
    }

    /// The block's drag actions by mode (vocabulary section 3). Unknown modes are not offered.
    private func dragActions(_ b: Block) -> [String: Action] {
        var out: [String: Action] = [:]
        for a in item.blockActions(b.id) where a.scope.level == "gesture" && a.scope.gesture == "drag" {
            let raw = a.props?["drag"]?.objectValue ?? [:]
            let mode = raw["mode"]?.stringValue ?? "move"
            guard ["move", "start", "end"].contains(mode), out[mode] == nil else { continue }
            out[mode] = a
        }
        return out
    }
}

/// Depends arrows from the end of one bar to the start of another.
struct Arrows: View {
    let links: [Halyard.Link]
    let rows: [TimelineRow]
    let origin: Date
    let dayWidth: CGFloat
    let rowHeight: CGFloat

    var body: some View {
        Canvas { ctx, _ in
            let index = Dictionary(rows.enumerated().map { ($1.id, $0) }, uniquingKeysWith: { a, _ in a })
            for l in links {
                guard let i = index[l.from], let j = index[l.to], let a = rows[i].span, let b = rows[j].span else { continue }
                let p0 = CGPoint(x: xPosition(a.end, origin: origin, dayWidth: dayWidth), y: 30 + (CGFloat(i) + 0.5) * rowHeight)
                let p1 = CGPoint(x: xPosition(b.start, origin: origin, dayWidth: dayWidth), y: 30 + (CGFloat(j) + 0.5) * rowHeight)
                var path = Path()
                path.move(to: p0)
                path.addCurve(to: p1, control1: CGPoint(x: p0.x + 16, y: p0.y), control2: CGPoint(x: p1.x - 16, y: p1.y))
                ctx.stroke(path, with: .color(.secondary), lineWidth: 1)
                var head = Path()
                head.move(to: p1)
                head.addLine(to: CGPoint(x: p1.x - 6, y: p1.y - 4))
                head.addLine(to: CGPoint(x: p1.x - 6, y: p1.y + 4))
                head.closeSubpath()
                ctx.fill(head, with: .color(.secondary))
            }
        }
    }
}

/// Overrun: amber dots, so it does not rely on colour alone (vocabulary 2).
struct OverrunDots: View {
    @Environment(\.halyardPalette) private var palette

    var body: some View {
        let c = palette.tone(.warning).mark
        Canvas { ctx, size in
            ctx.fill(Path(CGRect(origin: .zero, size: size)), with: .color(c.opacity(0.14)))
            for x in stride(from: CGFloat(2.5), to: size.width, by: 5) {
                for y in stride(from: CGFloat(2.5), to: size.height, by: 5) {
                    ctx.fill(Path(ellipseIn: CGRect(x: x - 1.3, y: y - 1.3, width: 2.6, height: 2.6)),
                        with: .color(c.opacity(0.9)))
                }
            }
        }
        .allowsHitTesting(false)
    }
}

/// A marker: a small flag with its pole through the row.
struct MarkerFlag: View {
    @Environment(\.halyardPalette) private var palette
    let tone: String

    var body: some View {
        let c = palette.tone(tone).mark
        Canvas { ctx, size in
            ctx.fill(Path(CGRect(x: 0, y: 0, width: 1.5, height: size.height)), with: .color(c))
            var flag = Path()
            flag.move(to: .zero)
            flag.addLine(to: CGPoint(x: 9, y: 3.5))
            flag.addLine(to: CGPoint(x: 0, y: 7))
            flag.closeSubpath()
            ctx.fill(flag, with: .color(c))
        }
        .overlay(alignment: .bottomLeading) { ToneIcon(tone: tone).font(.system(size: 7)).offset(x: 2) }
    }
}
