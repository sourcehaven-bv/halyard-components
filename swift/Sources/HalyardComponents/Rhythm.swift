import Halyard
import HalyardUI
import SwiftUI

/// The most moments a client draws (vocabulary 13).
let maxMoments = 60

/// The places on the line of a rhythm@1, from 0 to 1.
struct RhythmLine: Equatable {
    struct Moment: Equatable {
        let at: Double
        let path: String
    }

    var moments: [Moment] = []
    var next: Double?

    /// Nil when `from` and `to` do not span a time. A moment outside them is left out.
    init?(_ p: Components.RhythmV1) {
        guard let from = strictInstant(p.from), let to = strictInstant(p.to), to > from else { return nil }
        let place = { (s: String) -> Double? in
            guard let t = strictInstant(s), t >= from, t <= to else { return nil }
            return t.timeIntervalSince(from) / to.timeIntervalSince(from)
        }
        moments = p.moments.prefix(maxMoments).compactMap { m in place(m.at).map { Moment(at: $0, path: m.path) } }
        next = place(p.next)
    }
}

/// rhythm@1 (vocabulary 11.15): the summary, then the line. VoiceOver reads
/// the summary; the line is a picture of it.
struct RhythmView: View {
    @Environment(\.halyardAccent) private var accent
    @Environment(\.accessibilityReduceMotion) private var reduceMotion
    let item: BlockItem<Components.RhythmV1>

    var body: some View {
        VStack(alignment: .leading, spacing: 8) {
            Text(verbatim: item.props.summary).fixedSize(horizontal: false, vertical: true)
            if let line = RhythmLine(item.props) {
                GeometryReader { geo in
                    let x = { (at: Double) in 8 + (geo.size.width - 16) * at }
                    let y = geo.size.height / 2
                    Capsule().fill(.quaternary).frame(height: 1).position(x: geo.size.width / 2, y: y)
                    ForEach(Array(line.moments.enumerated()), id: \.offset) { _, m in
                        Circle().fill(.secondary).frame(width: 9, height: 9).position(x: x(m.at), y: y)
                    }
                    if let next = line.next {
                        Circle().fill(item.props.planned ? AnyShapeStyle(accent) : AnyShapeStyle(.background))
                            .overlay(Circle().strokeBorder(accent, lineWidth: 2))
                            .frame(width: 14, height: 14)
                            .position(x: x(next), y: y)
                    }
                }
                .frame(height: 20)
                .environment(\.layoutDirection, .leftToRight)
                .animation(reduceMotion ? nil : .smooth(duration: 0.35), value: line)
                .animation(.easeOut(duration: 0.25), value: item.props.planned)
                .accessibilityHidden(true)
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        .accessibilityElement(children: .combine)
    }
}
