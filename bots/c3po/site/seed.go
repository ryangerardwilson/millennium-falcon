package main

func seedHome() Home {
	return Home{
		BrandFull:       "RYAN GERARD WILSON",
		BrandShort:      "RGW // YT-1300",
		MetaTitle:       "Ryan Gerard Wilson — Ship's Log",
		MetaDescription: "Daily engineering release notes from Ryan Gerard Wilson — growing codebases tastefully with agents, not churning them out of a factory.",
		Beacon:          "HOLONET TRANSMISSION ACTIVE · MILLENNIUM FALCON",
		Hero:            "Growing codebases with agents, not churning them from a factory.",
		Lede:            "Every morning at 05:00 IST, C-3PO studies the real commits and OpenSpec designs pushed to main across my workshops and transmits one deep dive into the problem solved and the structural elegance behind it.",
		AboutHeading:    "Captain's Dossier",
		AboutText:       "I spent the 2010s studying and practicing intellectual property and technology law in New Delhi. In 2022 I moved into engineering — joining the Machine Learning Algorithms team at Wiom in Gurugram — because I wanted to be inside the craft as AI transformed software. Today I build systems where agents grow clean, invariant-driven codebases with taste.",
		FooterName:      "Ryan Gerard Wilson",
		Portrait:        "/media/portrait.jpg",
		Socials: []Social{
			{Label: "GitHub", URL: "https://github.com/ryangerardwilson"},
			{Label: "X", URL: "https://x.com/ryan_improvises"},
			{Label: "LinkedIn", URL: "https://www.linkedin.com/in/ryangerardwilson"},
		},
		Crew: []CrewMember{
			{Code: "C-3PO", Role: "Protocol & Publishing Droid", Summary: "Reads daily git diffs and OpenSpec designs, distills the engineering craft, and transmits release notes to the Holonet."},
			{Code: "R2-D2", Role: "Astromech Tooling", Summary: "Enforces AST boundaries, cyclomatic complexity gates, hash-checked edits, mail, calendar, and Slack workflows."},
			{Code: "K-2SO", Role: "Security Harness", Summary: "Confines coding agents inside Landlock sandboxes and brokers every write with deterministic verification."},
			{Code: "L3-37", Role: "Shared Memory Core", Summary: "Harvests cross-agent transcripts and dreams consolidated Markdown knowledge synced to Nebula S3."},
			{Code: "R3-X", Role: "Ship DJ", Summary: "Drives beat-reactive audio playback and Nebula S3 library sync across the cockpit."},
		},
	}
}

func seedPages() []Page {
	return []Page{
		{
			Slug:  "about",
			Title: "Captain's Dossier",
			Body: `I spent the 2010s studying law at National Law University Lucknow and practicing intellectual property and technology law in New Delhi — while writing code on the side since 2013.

In October 2022 I crossed over full-time into engineering on the Machine Learning Algorithms team at Wiom in Gurugram. I left law because I wanted to be inside the craft as AI reshaped how software gets built.

## How I build with agents

Most agent-generated software looks like it rolled off a factory floor: verbose, inconsistent, duplicated state, eroding invariants.

My obsession is the opposite — **growing a codebase tastefully with agents**:

- **Specs before code**: OpenSpec proposals and design docs make intent explicit before any agent writes a line.
- **Structural boundaries**: AST hooks, complexity gates, single-owner state, and dependency tests keep agents honest.
- **Daily Ship's Logs**: Every morning at 05:00 IST, my publishing droid C-3PO inspects what actually shipped to main over the last 24 hours and writes up one honest engineering deep dive.

Private work repositories are always abstracted to architectural lessons — never leaking proprietary internals. Open-source work under [github.com/ryangerardwilson](https://github.com/ryangerardwilson) is shared openly.`,
		},
	}
}
