package main

func seedHome() Home {
	return Home{
		BrandFull:       "RYAN GERARD WILSON",
		BrandShort:      "SOFTWARE & AI SYSTEMS",
		MetaTitle:       "Ryan Gerard Wilson — Engineering Notes",
		MetaDescription: "Daily engineering release notes from Ryan Gerard Wilson — growing clean software with coding agents instead of churning it out of a factory.",
		Beacon:          "DAILY ENGINEERING RELEASE NOTES",
		Hero:            "Growing codebases with agents, not churning them from a factory.",
		Lede:            "Every morning at 05:00 IST, an automated publishing pipeline studies the real code and design specs I pushed to main over the last 24 hours and writes one deep dive into the problem solved and the design behind it.",
		AboutHeading:    "About Me",
		AboutText:       "Former IP and technology lawyer turned machine learning and systems engineer. I build reliable software with coding agents — focusing on clear specs, strong invariants, and clean architecture.",
		FooterName:      "Ryan Gerard Wilson",
		Portrait:        "/media/portrait.jpg",
		Socials: []Social{
			{Label: "GitHub", URL: "https://github.com/ryangerardwilson"},
			{Label: "X", URL: "https://x.com/ryan_improvises"},
			{Label: "LinkedIn", URL: "https://www.linkedin.com/in/ryangerardwilson"},
		},
		Crew: []CrewMember{
			{Code: "PUBLISHER", Role: "Turns daily git diffs and design specs into plain-English release notes", Summary: "Reads commits pushed to main every morning, selects the most useful engineering lesson, and publishes a focused technical deep dive."},
			{Code: "CODE GUARD", Role: "AST boundaries, complexity gates, and hash-checked edits for agents", Summary: "Prevents coding agents from silently overwriting files, tangling dependencies, or inflating function complexity."},
			{Code: "SANDBOX", Role: "Isolates coding agents inside Linux Landlock sandboxes", Summary: "Confines agent sessions to explicit workspace paths and brokers writes with deterministic verification."},
			{Code: "MEMORY", Role: "Consolidates cross-agent session learnings into searchable notes", Summary: "Captures hard-won debugging context across coding sessions so agents start with institutional memory."},
			{Code: "WORKSPACE", Role: "Custom Linux desktop, tmux session manager, and keyboard-first setup", Summary: "Runs multiple coding agents side by side with live session telemetry and instant workspace switching."},
		},
	}
}

func seedPages() []Page {
	return []Page{
		{
			Slug:  "about",
			Title: "About Me",
			Body: `I spent the 2010s studying law at National Law University Lucknow and practicing intellectual property and technology law in New Delhi — while writing code on the side since 2013.

In October 2022 I moved full-time into software engineering on the Machine Learning Algorithms team at Wiom in Gurugram. I left law because I wanted to be inside the craft as AI changed how software gets built.

## How I build with coding agents

Most agent-generated software looks like it rolled off a factory floor: verbose, inconsistent, duplicated state, and eroding boundaries.

I focus on the opposite — **growing a codebase tastefully with agents**:

- **Design specs before code**: Written proposals and design docs make intent explicit before any agent writes a line.
- **Structural guardrails**: Automated AST hooks, complexity limits, single-owner state, and architecture tests keep agents honest.
- **Daily release notes**: Every morning at 05:00 IST, an automated workflow inspects what actually shipped to main over the past 24 hours and publishes one honest engineering breakdown.

Private work repositories are always abstracted to general engineering lessons — never leaking proprietary code or internal names. Open-source projects under [github.com/ryangerardwilson](https://github.com/ryangerardwilson) are shared openly.`,
		},
	}
}
