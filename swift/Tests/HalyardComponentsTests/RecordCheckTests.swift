import Foundation
import Testing

@testable import Halyard
@testable import HalyardComponents
@testable import HalyardUI

private struct ChannelVectors: Decodable {
    struct Case: Decodable {
        let kind: String
        let value: String
        let links: [String]
        let maps: String?
    }
    let cases: [Case]
}

@Test func channelLinksFollowTheVectors() throws {
    let data = try Data(contentsOf: fixtureDir.appending(path: "contact/channels.json"))
    let cases = try JSONDecoder().decode(ChannelVectors.self, from: data).cases
    #expect(cases.count > 5)
    for c in cases {
        let got = channelLinks(Components.Channel(["kind": .string(c.kind), "value": .string(c.value)]))
        #expect(got.map(\.href) == c.links + (c.maps.map { [$0] } ?? []), "\(c.kind) \(c.value)")
        for l in got { #expect(URL(string: l.href) != nil) }
    }
    let long = String(repeating: "a", count: 320) + "@example.org"
    #expect(channelLinks(Components.Channel(["kind": .string("email"), "value": .string(long)])).isEmpty)
}

@Test func aCheckNeedsAFieldAndAnOnValue() {
    var a = Action(id: "done", kind: "submit", label: "Mark as done", scope: Scope(level: "block"))
    a.props = ["check": .object(["field": .string("status"), "on": .string("Done")])]
    #expect(actionCheck(a)?.on == "Done")
    var confirm = a, many = a, open = a, bad = a
    confirm.confirm = "Sure?"
    many.many = true
    open.kind = "open"
    bad.props = ["check": .object(["field": .string("status")])]
    for x in [confirm, many, open, bad] { #expect(actionCheck(x) == nil) }
}

@MainActor @Test func tableRowsHaveACheckWhereTheClassListsIt() async throws {
    let (item, client) = try await lensItem("widgets/table-check.json", Components.TableV1.self)
    func block(_ id: ID) throws -> Block { try #require(item.page.blocks.first { $0.id == id }) }
    let first = try #require(recordCheck(block("t1"), item.blockActions("t1")))
    #expect(!first.on)
    #expect(recordCheck(try block("t2"), item.blockActions("t2"))?.on == true)
    // Fail closed (core 6.3).
    #expect(recordCheck(try block("t3"), item.blockActions("t3")) == nil)
    #expect(item.menuActions(try block("t1")).isEmpty)
    item.perform(first.action, subject: "t1", values: checkValues(true))
    try await settle(client, count: 1)
    let s = try #require(await client.submits.first)
    #expect(s.subject == "t1" && s.values == ["done": .string("true")])
}
