package main

// localizeHelpLanes translates the lane names; the names of programs and sites stay.
func localizeHelpLanes(lang string) []string {
	// A copy, because the list is shared.
	out := make([]string, len(helpLanes))
	// Go through the lanes.
	for i, l := range helpLanes {
		// "You" has a word; the others are names.
		out[i] = tp(lang, l)
	} // end of the lanes
	// Hand it back.
	return out
} // end of localizeHelpLanes

// localizeHelpTopic translates a topic's own texts into the language: the title, the introduction, the steps and the reading guide.
func localizeHelpTopic(lang string, t helpTopic) helpTopic {
	// The title and the introduction.
	t.Title, t.Intro = tp(lang, t.Title), tp(lang, t.Intro)
	// The steps as a copy.
	steps := make([]helpStep, len(t.Steps))
	// Go through them.
	for i, s := range t.Steps {
		// The lane stays; the words change.
		steps[i] = helpStep{Lane: s.Lane, Text: tp(lang, s.Text)}
	} // end of the steps
	// Use the copy.
	t.Steps = steps
	// The guide, with every empty explanation filled from its help bubble first, so that the bubble's words are translated too.
	guide := fillGuide(t.Guide)
	// Go through the parts.
	for i, part := range guide {
		// The heading and the paragraph.
		guide[i].Heading, guide[i].Text = tp(lang, part.Heading), tp(lang, part.Text)
		// The rows (a copy made by fillGuide).
		for j, row := range part.Rows {
			// Every column of the row.
			guide[i].Rows[j] = helpGuideRow{Figure: tp(lang, row.Figure), Means: tp(lang, row.Means), Better: tp(lang, row.Better), Example: tp(lang, row.Example)}
		} // end of the rows
	} // end of the parts
	// Use the translated guide.
	t.Guide = guide
	// Hand it back.
	return t
} // end of localizeHelpTopic

// buildHelpViews builds the diagrams of every topic once for a language.
func buildHelpViews(lang string) []helpTopicView {
	// The views.
	var views []helpTopicView
	// Go through the topics.
	for _, t := range helpTopics {
		// English as it always was.
		if lang == defaultLang {
			// The English view.
			views = append(views, buildHelpTopic(t))
			// Next topic.
			continue
		} // end of the English case
		// The translated view.
		views = append(views, buildHelpTopicIn(localizeHelpTopic(lang, t), localizeHelpLanes(lang), lang))
	} // end of the topics
	// Hand them back.
	return views
} // end of buildHelpViews
