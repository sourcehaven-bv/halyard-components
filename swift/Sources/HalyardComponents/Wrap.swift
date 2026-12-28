import SwiftUI

/// Lays views out in lines, as words: one that does not fit starts a new
/// line, and one wider than the line gets the whole line.
struct Wrap: Layout {
    var spacing: CGFloat = 10
    var lineSpacing: CGFloat = 2

    private func lines(_ width: CGFloat, _ views: Subviews) -> [(items: [(index: Int, size: CGSize)], height: CGFloat)] {
        var out: [(items: [(index: Int, size: CGSize)], height: CGFloat)] = []
        var x: CGFloat = 0
        for i in views.indices {
            var size = views[i].sizeThatFits(.unspecified)
            if size.width > width { size = views[i].sizeThatFits(ProposedViewSize(width: width, height: nil)) }
            if out.isEmpty || x + size.width > width {
                out.append(([], 0))
                x = 0
            }
            out[out.count - 1].items.append((i, size))
            out[out.count - 1].height = max(out[out.count - 1].height, size.height)
            x += size.width + spacing
        }
        return out
    }

    func sizeThatFits(proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) -> CGSize {
        let ls = lines(proposal.width ?? .infinity, subviews)
        let width = ls.map { l in l.items.reduce(0) { $0 + $1.size.width } + spacing * CGFloat(l.items.count - 1) }.max() ?? 0
        return CGSize(width: width, height: ls.reduce(0) { $0 + $1.height } + lineSpacing * CGFloat(max(ls.count - 1, 0)))
    }

    func placeSubviews(in bounds: CGRect, proposal: ProposedViewSize, subviews: Subviews, cache: inout ()) {
        var y = bounds.minY
        for line in lines(bounds.width, subviews) {
            var x = bounds.minX
            for item in line.items {
                subviews[item.index].place(at: CGPoint(x: x, y: y + (line.height - item.size.height) / 2), proposal: ProposedViewSize(item.size))
                x += item.size.width + spacing
            }
            y += line.height + lineSpacing
        }
    }
}
