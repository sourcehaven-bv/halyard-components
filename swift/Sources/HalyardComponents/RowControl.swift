import SwiftUI

/// A host supplies the state and a command. Only completion describes the
/// whole record. Other controls, including a plain checkbox, affect one field.
public enum RowControlStyle: String, CaseIterable, Sendable {
    case checkbox, completion, favourite, flag, pin
    case `switch`

    public func symbol(checked: Bool, active: Bool) -> String {
        switch self {
        case .checkbox: checked ? "checkmark.square.fill" : "square"
        case .completion: checked ? "checkmark.circle.fill" : active ? "circle.inset.filled" : "circle"
        case .favourite: checked ? "star.fill" : "star"
        case .flag: checked ? "flag.fill" : "flag"
        case .pin: checked ? "pin.fill" : "pin"
        case .switch: "switch.2"
        }
    }
}

public struct RowToggle: View {
    private let style: RowControlStyle
    private let checked: Bool
    private let active: Bool
    private let label: String
    private let toggle: (() -> Void)?

    public init(style: RowControlStyle, checked: Bool, active: Bool = false,
                label: String, toggle: (() -> Void)?) {
        self.style = style
        self.checked = checked
        self.active = active
        self.label = label
        self.toggle = toggle
    }

    private var color: Color {
        if checked && style == .completion { return .green }
        if checked && style == .favourite { return .orange }
        if checked || (active && style == .completion) { return .accentColor }
        return .secondary
    }

    public var body: some View {
        Group {
            if style == .switch {
                Toggle(isOn: Binding(get: { checked }, set: { if $0 != checked { toggle?() } })) {
                    Text(verbatim: label)
                }.toggleStyle(.switch).labelsHidden().fixedSize()
            } else {
                Button { toggle?() } label: {
                    Image(systemName: style.symbol(checked: checked, active: active))
                        .font(.title3).foregroundStyle(color)
                        #if os(iOS)
                        .frame(width: 44, height: 44).contentShape(Rectangle())
                        #endif
                }.buttonStyle(.borderless)
                    .accessibilityAddTraits(checked ? .isSelected : [])
            }
        }.disabled(toggle == nil).accessibilityLabel(Text(verbatim: label)).help(label)
    }
}

/// A menu always presents explicit targets. It never advances a choice on tap.
public struct RowChoicePill<Options: View>: View {
    private let label: String
    private let value: String
    private let enabled: Bool
    private let options: Options

    public init(label: String, value: String, enabled: Bool, @ViewBuilder options: () -> Options) {
        self.label = label
        self.value = value
        self.enabled = enabled
        self.options = options()
    }

    public var body: some View {
        Menu { options } label: {
            HStack(spacing: 4) {
                Text(verbatim: value).lineLimit(2)
                if enabled { Image(systemName: "chevron.down").imageScale(.small) }
            }
            .font(.caption.weight(.medium))
            .padding(.horizontal, 9).padding(.vertical, 5)
            .background(.tint.opacity(0.12), in: Capsule())
            #if os(iOS)
            .frame(minHeight: 44).contentShape(Rectangle())
            #endif
        }.menuIndicator(.hidden).menuStyle(.borderlessButton)
            .disabled(!enabled).accessibilityLabel(Text(verbatim: label))
            .accessibilityValue(Text(verbatim: value))
    }
}
