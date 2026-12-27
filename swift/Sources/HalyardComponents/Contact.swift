import Halyard
import HalyardUI
import SwiftUI

/// Limits of contact@1 (vocabulary 13). A longer value opens nothing.
let maxChannels = 20
private let maxChannelValue = 320
private let maxChannelAddress = 1000

/// What a client can do with a channel (vocabulary 11.14).
enum ChannelVerb: CaseIterable {
    case call, text, mail, map, web

    var symbol: String {
        switch self {
        case .call: "phone.fill"
        case .text: "message.fill"
        case .mail: "envelope.fill"
        case .map: "map.fill"
        case .web: "safari.fill"
        }
    }

    var message: CMsg {
        switch self {
        case .call: .contactCall
        case .text: .contactText
        case .mail: .contactMail
        case .map: .contactMap
        case .web: .contactWeb
        }
    }
}

struct ChannelLink: Equatable {
    let verb: ChannelVerb
    let href: String
}

private let asciiDigits = Set("0123456789")
private let asciiLetters = Set("abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ")

private func phoneNumber(_ value: String) -> String? {
    var n = value
    if n.hasPrefix("+"), let zero = n.range(of: "(0)") { n.removeSubrange(zero) }
    n.removeAll { " -.()".contains($0) }
    let digits = n.hasPrefix("+") ? n.dropFirst() : n[...]
    return (5...15).contains(digits.count) && digits.allSatisfy(asciiDigits.contains) ? n : nil
}

private func isEmail(_ value: String) -> Bool {
    let parts = value.split(separator: "@", omittingEmptySubsequences: false)
    guard parts.count == 2, !parts[0].isEmpty, parts[0].allSatisfy({ asciiLetters.contains($0) || asciiDigits.contains($0) || "._+-".contains($0) })
    else { return false }
    let host = parts[1].split(separator: ".", omittingEmptySubsequences: false)
    return host.count > 1 && host.allSatisfy { l in
        !l.isEmpty && l.allSatisfy { asciiLetters.contains($0) || asciiDigits.contains($0) || $0 == "-" }
    }
}

/// The links offered for a channel, in order (vocabulary 11.14). None when
/// the value breaks the rules of its kind: it is then drawn as text.
func channelLinks(_ c: Components.Channel) -> [ChannelLink] {
    let v = c.value
    if c.kind == .web {
        return fieldLink(v).map { $0.mail ? [] : [ChannelLink(verb: .web, href: v)] } ?? []
    }
    guard !v.isEmpty, v.unicodeScalars.count <= (c.kind == .address ? maxChannelAddress : maxChannelValue) else { return [] }
    switch c.kind {
    case .phone:
        return phoneNumber(v).map { [ChannelLink(verb: .call, href: "tel:\($0)")] } ?? []
    case .mobile:
        return phoneNumber(v).map { [ChannelLink(verb: .call, href: "tel:\($0)"), ChannelLink(verb: .text, href: "sms:\($0)")] } ?? []
    case .email:
        return isEmail(v) ? [ChannelLink(verb: .mail, href: "mailto:\(v)")] : []
    default:
        // Encoded as one query value, so nothing in it adds a parameter.
        let plain = CharacterSet(charactersIn: "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789-._~")
        return v.addingPercentEncoding(withAllowedCharacters: plain).map { [ChannelLink(verb: .map, href: "https://maps.apple.com/?q=\($0)")] } ?? []
    }
}

/// contact@1 (vocabulary 11.14): the name with a button per way to reach
/// them, then every channel with its value, as in the Contacts app of each
/// platform. A web page asks before it opens; the others show their value.
struct ContactView: View {
    @Environment(\.openURL) private var openURL
    @Environment(\.halyardAccent) private var accent
    @Environment(\.halyardStrings) private var strings
    let item: BlockItem<Components.ContactV1>

    private struct Way: Identifiable {
        let id: Int
        let channel: Components.Channel
        let links: [ChannelLink]
    }

    private var ways: [Way] {
        item.props.channels.prefix(maxChannels).enumerated().filter { !$1.value.isEmpty }
            .map { Way(id: $0, channel: $1, links: channelLinks($1)) }
    }

    var body: some View {
        let ways = ways
        #if os(macOS)
        VStack(alignment: .leading, spacing: 16) {
            HStack(spacing: 14) {
                avatar(56)
                VStack(alignment: .leading, spacing: 2) { heading }
            }
            HStack(spacing: 8) { buttons(ways) }.buttonStyle(.bordered)
            Grid(alignment: .leadingFirstTextBaseline, horizontalSpacing: 14, verticalSpacing: 8) {
                ForEach(ways) { w in
                    GridRow {
                        Text(verbatim: w.channel.label).foregroundStyle(.secondary).gridColumnAlignment(.trailing)
                        value(w)
                    }
                }
            }
        }
        .frame(maxWidth: .infinity, alignment: .leading)
        #else
        VStack(spacing: 16) {
            VStack(spacing: 4) {
                avatar(80).padding(.bottom, 6)
                heading.multilineTextAlignment(.center)
            }
            HStack(alignment: .top, spacing: 10) { buttons(ways) }
            VStack(spacing: 0) {
                ForEach(ways) { w in
                    if w.id != ways.first?.id { Divider().padding(.leading, 14) }
                    VStack(alignment: .leading, spacing: 2) {
                        Text(verbatim: w.channel.label).font(.footnote).foregroundStyle(.secondary)
                        value(w)
                    }
                    .frame(maxWidth: .infinity, minHeight: 44, alignment: .leading)
                    .padding(.horizontal, 14).padding(.vertical, 6)
                }
            }
            .background(Color(uiColor: .secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 12))
        }
        .frame(maxWidth: .infinity)
        #endif
    }

    @ViewBuilder private func avatar(_ size: CGFloat) -> some View {
        if let name = item.name, !name.isEmpty {
            Face(decorFace(item.block) ?? FaceName(name: name, path: ""), size: size)
        }
    }

    @ViewBuilder private var heading: some View {
        NameText(item.name).font(.title2.weight(.semibold)).accessibilityAddTraits(.isHeader)
        if !item.props.detail.isEmpty { Text(verbatim: item.props.detail).foregroundStyle(.secondary) }
    }

    /// One button per verb: it opens the only channel, or asks which one.
    private func buttons(_ ways: [Way]) -> some View {
        ForEach(ChannelVerb.allCases, id: \.self) { verb in
            let targets = ways.flatMap { w in w.links.filter { $0.verb == verb }.map { (w.channel, $0) } }
            if let (only, link) = targets.first {
                let label = strings(verb.message)
                if targets.count == 1 {
                    Button { open(link) } label: { face(verb, label) }
                        .help(Text(verbatim: only.value))
                        .accessibilityLabel(Text(verbatim: "\(label), \(only.value)"))
                } else {
                    Menu {
                        ForEach(Array(targets.enumerated()), id: \.offset) { _, t in
                            Button { open(t.1) } label: { Text(verbatim: t.0.label.isEmpty ? t.0.value : "\(t.0.label): \(t.0.value)") }
                        }
                    } label: { face(verb, label) }
                    .fixedSize(horizontal: isMac, vertical: true)
                    .accessibilityLabel(Text(verbatim: label))
                }
            }
        }
    }

    private var isMac: Bool {
        #if os(macOS)
        true
        #else
        false
        #endif
    }

    @ViewBuilder private func face(_ verb: ChannelVerb, _ label: String) -> some View {
        #if os(macOS)
        Label { Text(verbatim: label) } icon: { Image(systemName: verb.symbol) }
        #else
        VStack(spacing: 4) {
            Image(systemName: verb.symbol).font(.body)
            Text(verbatim: label).font(.caption).lineLimit(1).minimumScaleFactor(0.8)
        }
        .foregroundStyle(accent)
        .frame(maxWidth: .infinity, minHeight: 54)
        .background(Color(uiColor: .secondarySystemGroupedBackground), in: RoundedRectangle(cornerRadius: 12))
        #endif
    }

    @ViewBuilder private func value(_ w: Way) -> some View {
        if let link = w.links.first {
            Button { open(link) } label: { Text(verbatim: w.channel.value).multilineTextAlignment(.leading) }
                .buttonStyle(.plain).foregroundStyle(accent)
        } else {
            Text(verbatim: w.channel.value).textSelection(.enabled)
        }
    }

    private func open(_ link: ChannelLink) {
        if link.verb == .web { item.openExternal(link.href) } else if let url = URL(string: link.href) { openURL(url) }
    }
}
