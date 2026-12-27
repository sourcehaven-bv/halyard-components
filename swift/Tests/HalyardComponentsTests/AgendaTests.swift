import Foundation
import Testing

@testable import Halyard
@testable import HalyardComponents
@testable import HalyardUI

@MainActor @Test func aFormOfOneTextStandsOnOneLine() async throws {
    let (item, _) = try await lensItem("widgets/agenda-day.json", Components.AgendaV1.self)
    let day = try #require(item.root.children.first { $0.markup?.id == "g:day" })
    let form = try #require(day.children.first { $0.markup?.id == "form:topic" })
    #expect(allBlocks(form).count == 1)
    #expect(item.buttonActions("form:topic").map(\.kind) == ["submit"])
    #expect(allBlocks(form).first?.props?["placeholder"]?.stringValue == "Add a topic")
    #expect(lineAction(item, form)?.id == "add")
}

@MainActor @Test func aFormWithoutAPlaceholderIsAnOrdinaryForm() async throws {
    let (item, _) = try await lensItem("widgets/agenda-day.json", Components.AgendaV1.self) { p in
        let i = p.blocks.firstIndex { $0.id == "text" }!
        p.blocks[i].props?["placeholder"] = nil
    }
    let form = try #require(item.root.children.flatMap(\.children).first { $0.markup?.id == "form:topic" })
    #expect(lineAction(item, form) == nil)
}

@MainActor @Test func anEmptyInputTypeIsText() async throws {
    let (item, _) = try await lensItem("widgets/agenda-day.json", Components.AgendaV1.self) { p in
        let i = p.blocks.firstIndex { $0.id == "text" }!
        p.blocks[i].props?["input"] = .string("")
    }
    let form = try #require(item.root.children.flatMap(\.children).first { $0.markup?.id == "form:topic" })
    #expect(lineAction(item, form)?.id == "add")
}

@Test func anAgendaTimeNeedsATimeOfDay() {
    #expect(agendaTime(Components.Span(["start": .string("2026-12-24"), "end": .string("2026-12-24")])) == nil)
    #expect(agendaTime(Components.Span(["start": .string("2026-12-24T11:00:00Z"), "end": .string("2026-12-24T12:00:00Z")])) != nil)
}
