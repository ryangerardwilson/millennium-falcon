package main

func seedHome() Home {
	return Home{
		BrandFull:       "RYAN GERARD WILSON",
		BrandShort:      "SOFTWARE & AI SYSTEMS",
		MetaTitle:       "Ryan Gerard Wilson — Engineering Notes",
		MetaDescription: "I shepherd coding agents from Millennium Falcon, my open-source Linux workstation—turning specs, guardrails, and daily commits into clean, durable software.",
		Beacon:          "DAILY ENGINEERING RELEASE NOTES",
		Hero:            "Growing codebases with agents, not churning them from a factory.",
		Lede:            "Every morning at 05:00 IST, an automated publishing pipeline studies the real code and design specs I pushed to main over the last 24 hours and writes one deep dive into the problem solved and the design behind it.",
		AboutHeading:    "About Me",
		AboutText:       "I shepherd coding agents from Millennium Falcon, my open-source Linux workstation—turning specs, guardrails, and daily commits into clean, durable software.",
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
			Body: `I am a software and machine learning engineer shepherding coding agents from [Millennium Falcon](https://github.com/ryangerardwilson/millennium-falcon), my open-source Linux workstation built around keyboard-first tooling and multi-agent workflows.

Most agent-generated software looks like it rolled off a factory floor: verbose, inconsistent, duplicated state, and quietly eroding boundaries. I spend my time on the opposite craft — **shepherding coding agents to grow clean, durable codebases with taste**.

## How I build with coding agents

- **Design specs before code**: Written proposals and design docs make intent explicit before any agent writes a line.
- **Executable guardrails**: Automated AST hooks, cyclomatic complexity limits, single-owner state, and architecture tests keep agents honest across long sessions.
- **Sandboxed execution**: Coding agents run inside strict Linux Landlock sandboxes with audited writes and shared cross-session memory.
- **Daily release notes**: Every morning at 05:00 IST, an automated pipeline studies what actually shipped to main over the past 24 hours and publishes one honest engineering breakdown here.

Private work repositories are always abstracted into general engineering lessons — never leaking proprietary code or internal names. Open-source projects under [github.com/ryangerardwilson](https://github.com/ryangerardwilson) are shared openly.`,
		},
	}
}
