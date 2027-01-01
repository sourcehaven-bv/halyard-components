import SwiftUI

/// Portable icon identifiers shared with the web icon set.
public let rowSymbols: [String: String] = [
    "alarm": "alarm",
    "archive": "archivebox",
    "attachment": "paperclip",
    "award": "medal",
    "battery": "battery.100",
    "beaker": "testtube.2",
    "bed": "bed.double",
    "bell": "bell",
    "book": "book",
    "bookmark": "bookmark",
    "briefcase": "briefcase",
    "bug": "ladybug",
    "calculator": "plus.forwardslash.minus",
    "calendar": "calendar",
    "camera": "camera",
    "car": "car",
    "card": "creditcard",
    "cart": "cart",
    "chart-bar": "chart.bar",
    "chart-pie": "chart.pie",
    "checklist": "checklist",
    "clipboard": "clipboard",
    "clock": "clock",
    "cloud": "cloud",
    "code": "chevron.left.forwardslash.chevron.right",
    "compass": "safari",
    "dashboard": "square.grid.2x2",
    "document": "doc.text",
    "droplet": "drop",
    "edit": "pencil",
    "flag": "flag",
    "flame": "flame",
    "folder": "folder",
    "folder-open": "folder",
    "gauge": "gauge",
    "globe": "globe.americas",
    "graduation": "graduationcap",
    "grid": "square.grid.2x2",
    "hammer": "hammer",
    "headphones": "headphones",
    "heart": "heart",
    "history": "clock.arrow.circlepath",
    "hourglass": "hourglass",
    "idea": "lightbulb",
    "image": "photo",
    "inbox": "tray",
    "key": "key",
    "laptop": "laptopcomputer",
    "leaf": "leaf",
    "library": "books.vertical",
    "link": "link",
    "list": "list.bullet",
    "location": "location",
    "lock": "lock",
    "mail": "envelope",
    "map": "map",
    "message": "bubble.left",
    "money": "banknote",
    "moon": "moon",
    "music": "music.note",
    "network": "network",
    "note": "note.text",
    "organization": "building.2",
    "package": "shippingbox",
    "palette": "paintpalette",
    "pause": "pause",
    "phone": "phone",
    "pin": "pin",
    "plane": "airplane",
    "play": "play",
    "plus": "plus",
    "printer": "printer",
    "puzzle": "puzzlepiece",
    "rocket": "paperplane",
    "scale": "scalemass",
    "search": "magnifyingglass",
    "settings": "gearshape",
    "shield": "shield",
    "ship": "sailboat",
    "snow": "snowflake",
    "sparkles": "sparkles",
    "star": "star",
    "sun": "sun.max",
    "table": "tablecells",
    "tag": "tag",
    "target": "target",
    "terminal": "terminal",
    "timer": "timer",
    "tree": "tree",
    "trophy": "trophy",
    "truck": "box.truck",
    "user": "person",
    "users": "person.2",
    "video": "video",
    "wifi": "wifi",
    "wrench": "wrench.fill",
    "zap": "bolt",
]

/// The search field belongs to the host so the grid can be embedded in
/// both an appearance editor and a compact popover.
public struct SymbolGrid: View {
    private let groups: [(String, [String])]
    private let selected: String
    private let name: (String) -> String
    private let symbol: (String) -> String
    private let choose: (String) -> Void
    private let color: Color
    private let size: CGFloat

    public init(groups: [(String, [String])], selected: String, color: Color = .accentColor,
                size: CGFloat = 44, name: @escaping (String) -> String,
                symbol: @escaping (String) -> String, choose: @escaping (String) -> Void) {
        self.groups = groups
        self.selected = selected
        self.name = name
        self.symbol = symbol
        self.choose = choose
        self.color = color
        self.size = size
    }

    public var body: some View {
        ScrollView {
            LazyVGrid(columns: [GridItem(.adaptive(minimum: size), spacing: 8)], alignment: .leading, spacing: 6) {
                ForEach(groups, id: \.0) { group in
                    Section {
                        ForEach(group.1, id: \.self) { key in
                            Button { choose(key) } label: {
                                Image(systemName: symbol(key)).font(.title2)
                                    .foregroundStyle(key == selected ? color : .primary)
                                    .frame(width: size, height: size)
                                    .background(key == selected ? color.opacity(0.16) : .clear, in: .rect(cornerRadius: 8))
                                    .contentShape(Rectangle())
                            }.buttonStyle(.plain)
                                .accessibilityLabel(Text(verbatim: name(key)))
                                .accessibilityAddTraits(key == selected ? .isSelected : [])
                                .help(name(key))
                        }
                    } header: {
                        if !group.0.isEmpty { Text(verbatim: group.0).font(.headline).foregroundStyle(.secondary).padding(.top, 6) }
                    }
                }
            }
        }.overlay {
            if groups.allSatisfy({ $0.1.isEmpty }) { Text("No matching icons").foregroundStyle(.secondary) }
        }
    }
}
