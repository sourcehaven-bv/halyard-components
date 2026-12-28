package keel

import "time"

// newStore returns the sample data. Every person and conversation in it is
// invented. Dates are relative to now, so the app always has a today.
func newStore(now func() time.Time) *store {
	s := &store{now: now, next: 100}
	d := func(n int) string { return addDays(s.today(), n) }
	// The birthday of someone n days from now.
	born := func(n int) string { return d(n)[5:] }

	s.people = []*person{
		{id: "p1", name: "Noor Smit", role: "Product designer", circle: reports, mobile: "+31 6 5550 1234", email: "noor@example.org", birthday: "04-18", every: 7,
			goal: "Lead a project from first idea to launch", goalNext: "Run the kick-off of the new booking flow"},
		{id: "p2", name: "Daan Visser", role: "Engineer", circle: reports, mobile: "+31 6 5550 2288", email: "daan@example.org", birthday: born(5), every: 7,
			goal: "Explain technical choices to people outside the team", goalNext: "Give a short talk at the January demo"},
		{id: "p3", name: "Yara Haddad", role: "Engineer", circle: reports, mobile: "+31 6 5550 3310", email: "yara@example.org", birthday: "08-30", every: 14,
			goal: "Become the person others ask about data", goalNext: "Pair with Daan on the import"},
		{id: "p4", name: "Milan Kovač", role: "My manager", circle: "Work", phone: "+31 20 555 0110", email: "milan@example.org", every: 14},
		{id: "p5", name: "Sam Okoro", role: "Finance", circle: "Work", email: "sam.okoro@example.org", every: 30},
		{id: "p6", name: "Ines Postma", role: "Sister", circle: "Family", mobile: "+31 6 5550 6677", birthday: born(12), every: 7},
		{id: "p7", name: "Joost Postma", role: "Father", circle: "Family", phone: "+31 30 555 0177", address: "Vredenburg 40, Utrecht", birthday: "02-11", every: 7},
		{id: "p8", name: "Sam Linden", role: "Friend from university", circle: "Friends", mobile: "+31 6 5550 5512", birthday: "06-03", every: 30},
		{id: "p9", name: "Femke Aalders", role: "Running partner", circle: "Friends", mobile: "+31 6 5550 9081", every: 14},
	}

	talkOn := func(id, person, kind string, n int, clock, notes string) *talk {
		return &talk{id: id, person: person, kind: kind, day: d(n), time: clock, minutes: 30, notes: notes, closed: n < 0}
	}
	s.talks = []*talk{
		talkOn("k1", "p1", "One-to-one", 0, "14:00", ""),
		talkOn("k2", "p4", "One-to-one", 0, "16:00", ""),
		talkOn("k3", "p2", "One-to-one", 3, "10:00", ""),
		talkOn("k4", "p6", "Dinner", 1, "18:30", ""),
		talkOn("k5", "p9", "Coffee", 5, "09:00", ""),

		talkOn("k10", "p1", "One-to-one", -7, "14:00", "The research with six customers went well. Noor wants more say in what we build next. The handover to the engineers still feels late: designs arrive in the same week as the work."),
		talkOn("k11", "p1", "One-to-one", -14, "14:00", "Talked about the new team layout. Noor is happy with it, and would like one day a week without meetings."),
		talkOn("k12", "p1", "One-to-one", -20, "15:30", "Short one. Holiday plans, and the booking flow."),
		talkOn("k13", "p1", "Review", -34, "11:00", "Half-year review. Noor asked for a project to lead."),
		talkOn("k14", "p2", "One-to-one", -4, "10:00", "Daan is proud of the faster import. The talk in January feels scary; we will practise it together."),
		talkOn("k15", "p2", "One-to-one", -11, "10:00", "On-call was quiet. Daan would like to mentor the new intern."),
		talkOn("k16", "p3", "One-to-one", -13, "13:00", "Yara wants to learn more about data modelling. The commute is long; two days at home works better."),
		talkOn("k17", "p3", "One-to-one", -27, "13:00", "First weeks on the team. Everybody was welcoming."),
		talkOn("k18", "p4", "One-to-one", -14, "16:00", "Budget for next year is nearly done. Milan wants a plan for the team by the end of the month."),
		talkOn("k19", "p7", "Call", -9, "19:00", "Dad's knee is better. He is reading about Portugal and wants to go in spring."),
		talkOn("k20", "p6", "Call", -8, "20:00", "Ines starts the new job in January."),
		talkOn("k21", "p8", "Dinner", -33, "19:00", "Sam is moving to Haarlem in the new year."),
		talkOn("k22", "p9", "Coffee", -9, "09:00", "Signed up for the ten kilometres in March."),
		talkOn("k23", "p5", "Coffee", -21, "10:30", "Sam explained how the travel budget works."),
	}

	s.topics = []*topic{
		{id: "o1", person: "p1", text: "Get designs to the engineers a week earlier", by: fromMe},
		{id: "o2", person: "p1", text: "A day a week without meetings", by: fromThe},
		{id: "o3", person: "p1", text: "Who joins the booking project", by: fromThe},
		{id: "o4", person: "p1", text: "Say that the customer interviews changed our plan for the better", by: fromMe, private: true},
		{id: "o5", person: "p2", text: "Practise the January talk", by: fromThe},
		{id: "o6", person: "p2", text: "Mentoring the intern", by: fromThe},
		{id: "o7", person: "p3", text: "How the first month at home two days a week went", by: fromMe},
		{id: "o8", person: "p4", text: "Team plan for next year", by: fromThe},
		{id: "o9", person: "p4", text: "Give Noor the booking project", by: fromMe},
		{id: "o10", person: "p7", text: "Portugal in spring: dates", by: fromThe},
		{id: "o11", person: "p2", text: "Interrupting others in planning meetings", by: fromMe, private: true},
		{id: "o20", person: "p1", text: "What we learned from the customer interviews", by: fromThe, talk: "k10"},
		{id: "o21", person: "p1", text: "Holiday in the last week of December", by: fromThe, talk: "k10"},
	}

	s.tasks = []*task{
		{id: "t1", title: "Ask Milan for the booking project", whose: mine, person: "p1", talk: "k10", due: d(0), time: "", notes: "- [x] Write down what Noor would lead\n- [ ] Ask who covers the design system\n- [ ] Tell Noor what Milan said"},
		{id: "t2", title: "Send the notes of the research sessions", whose: theirs, person: "p1", talk: "k10", due: d(0)},
		{id: "t3", title: "Read the first draft of the talk", whose: mine, person: "p2", talk: "k14", due: d(-1)},
		{id: "t4", title: "Finish the team plan", whose: mine, person: "p4", talk: "k18", due: d(0), time: "11:00"},
		{id: "t5", title: "Book a table for Ines", whose: mine, person: "p6", due: d(0), time: "12:30"},
		{id: "t6", title: "Find a present for Daan", whose: mine, person: "p2", due: d(3)},
		{id: "t7", title: "Share the outline of the talk", whose: theirs, person: "p2", talk: "k14", due: d(2)},
		{id: "t8", title: "Send the data modelling course", whose: mine, person: "p3", talk: "k16", due: d(4)},
		{id: "t9", title: "Look up flights to Porto", whose: mine, person: "p7", talk: "k19", due: d(6)},
		{id: "t10", title: "Return the running watch", whose: theirs, person: "p9", talk: "k22", due: d(-2)},
		{id: "t11", title: "Renew the passport", whose: mine, due: d(9)},
		{id: "t12", title: "Approve the travel budget", whose: theirs, person: "p5", talk: "k23", due: d(7)},
		{id: "t13", title: "Water the plants at the office", whose: mine, due: d(0), status: done, doneAt: now()},
	}
	for _, t := range s.tasks {
		if t.status == "" {
			t.status = todo
		}
	}
	return s
}
