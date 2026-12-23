package main

func seedHome() Home {
	return Home{
		BrandFull:       "ryangerardwilson.",
		BrandShort:      "rgw.",
		MetaTitle:       "Ryan Gerard Wilson, engineer and former intellectual property lawyer",
		MetaDescription: "Essays by Ryan Gerard Wilson. He studied law at National Law University Lucknow, worked at intellectual property and technology law firms in New Delhi, and has been on the Machine Learning Algorithms team at Wiom since October 2022.",
		Hero:            "I write essays here, now and then.",
		Lede:            "I trained in law, practised it for seven years, and moved to engineering in 2022. I write here about what I notice along the way.",
		AboutHeading:    "About",
		AboutText:       "I studied law at National Law University Lucknow, and I have been writing code since 2013, when I was still in law school. From 2015 to 2022 I worked at boutique intellectual property and technology law firms in New Delhi. I left because I wanted to be nearer the work as AI changed it. In October 2022 I joined the Machine Learning Algorithms team at Wiom in Gurugram, where I still work. Before Wiom, I built three products and shut them down. I spent too long building.",
		CTATitle:        "A *letter* when I publish",
		CTALede:         "Subscribe and you'll receive a letter from ryan@wilsonfamilyoffice.in now, and another when I publish an essay.",
		CTAFine:         "No spam. Unsubscribe anytime.",
		FooterName:      "Ryan Gerard Wilson",
		Socials: []Social{
			{Label: "GitHub", URL: "https://github.com/ryangerardwilson"},
		},
	}
}

func seedPosts() []Post {
	return nil
}

func seedPages() []Page {
	return []Page{
		{
			Slug:  "about",
			Title: "Hi, I'm Ryan.",
			Body: `I studied law at National Law University Lucknow. I was writing code by 2013, while still in law school. From 2015 to 2022 I worked at boutique intellectual property and technology law firms in New Delhi.

I left law because I wanted to be nearer the work as AI changed it. In October 2022 I joined the Machine Learning Algorithms team at Wiom, in Gurugram. I am still there.

Before Wiom, I built three products: a personal finance tool, a case-management tool for law firms, and a goal planner. I spent too long building, and I shut all three down.

A sentence from that time remains in [crusade](https://github.com/ryangerardwilson/crusade): when X happens, I want Y outcome so I can Z.

There is a [subscribe form](/#subscribe) on the home page.`,
		},
		{
			Slug:  "privacy",
			Title: "Privacy",
			Body: `If you subscribe, I store the email address you typed and the time you typed it. I send letters to that address from ryan@wilsonfamilyoffice.in when you join and when an essay is published. You can take it off the list from the unsubscribe page.

The admin sign-in uses Google. Only one address is allowed in. I do not sell the list, and I do not pass it to an ad network.

The essays are public. Drafts stay on the desk until they are published.`,
		},
		{
			Slug:  "fulfillment",
			Title: "Fulfillment",
			Body: `Essays and guides are delivered on this site when they are published. Nothing is shipped, and there is no separate download to wait for.

If a guide is replaced, the new version is the one on the page.`,
		},
	}
}
