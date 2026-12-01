package cups

import "sort"

const (
	duplexOptionKey = "Duplex"
	oneSidedChoice  = "None"
)

// OneSidedFromChoices builds the one-sided setting of a Duplex option from its
// current default and its choice names. It returns nil when the option has no
// 2-sided choice.
func OneSidedFromChoices(defaultChoice string, choices []string) *OneSidedSetting {
	twoSided := make([]string, 0, len(choices))
	for _, c := range choices {
		if c != oneSidedChoice {
			twoSided = append(twoSided, c)
		}
	}
	if len(twoSided) == 0 {
		return nil
	}
	sort.Strings(twoSided)
	restore := twoSided[0]
	for _, c := range twoSided {
		if c == "DuplexNoTumble" {
			restore = c
		}
	}
	return &OneSidedSetting{Enabled: defaultChoice == oneSidedChoice, TwoSidedChoice: restore}
}

// OneSidedFromPPD reads the one-sided setting from a queue's PPD.
func OneSidedFromPPD(ppd *PPDSummary) *OneSidedSetting {
	labels, ok := ppd.ChoiceLabels[duplexOptionKey]
	if !ok {
		return nil
	}
	choices := make([]string, 0, len(labels))
	for name := range labels {
		choices = append(choices, name)
	}
	return OneSidedFromChoices(ppd.Defaults[duplexOptionKey], choices)
}

// OneSidedFromOptions reads the one-sided setting from a queue's option list.
func OneSidedFromOptions(opts *PrinterOptionsResponse) *OneSidedSetting {
	for _, o := range opts.General {
		if o.Key != duplexOptionKey {
			continue
		}
		choices := make([]string, 0, len(o.Choices))
		for _, c := range o.Choices {
			choices = append(choices, c.Name)
		}
		return OneSidedFromChoices(o.CurrentValue, choices)
	}
	return nil
}
