package cups

import (
	"fmt"
	"testing"
)

const duplexPPD = `*PPD-Adobe: "4.3"
*NickName: "Test Duplex Printer"
*OpenUI *Duplex/2-Sided Printing: PickOne
*OrderDependency: 50 AnySetup *Duplex
*DefaultDuplex: %s
*Duplex None/Off: "<</Duplex false>>setpagedevice"
*Duplex DuplexTumble/Short-Edge: "<</Duplex true/Tumble true>>setpagedevice"
*Duplex DuplexNoTumble/Long-Edge: "<</Duplex true/Tumble false>>setpagedevice"
*CloseUI: *Duplex
`

func TestOneSidedFromChoices(t *testing.T) {
	cases := []struct {
		name        string
		def         string
		choices     []string
		wantNil     bool
		wantEnabled bool
		wantRestore string
	}{
		{"one-sided default", "None", []string{"None", "DuplexNoTumble", "DuplexTumble"}, false, true, "DuplexNoTumble"},
		{"two-sided default", "DuplexNoTumble", []string{"None", "DuplexNoTumble", "DuplexTumble"}, false, false, "DuplexNoTumble"},
		{"short edge only", "DuplexTumble", []string{"None", "DuplexTumble"}, false, false, "DuplexTumble"},
		{"no two-sided choice", "None", []string{"None"}, true, false, ""},
		{"no choices", "", nil, true, false, ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got := OneSidedFromChoices(c.def, c.choices)
			if c.wantNil {
				if got != nil {
					t.Fatalf("got %+v, want nil", got)
				}
				return
			}
			if got == nil {
				t.Fatal("got nil")
			}
			if got.Enabled != c.wantEnabled || got.TwoSidedChoice != c.wantRestore {
				t.Fatalf("got %+v, want enabled=%v restore=%q", got, c.wantEnabled, c.wantRestore)
			}
		})
	}
}

func TestOneSidedFromPPD(t *testing.T) {
	for def, want := range map[string]bool{"None": true, "DuplexNoTumble": false} {
		got := OneSidedFromPPD(ParsePPDSummary([]byte(fmt.Sprintf(duplexPPD, def))))
		if got == nil || got.Enabled != want || got.TwoSidedChoice != "DuplexNoTumble" {
			t.Fatalf("default %s: got %+v, want enabled=%v", def, got, want)
		}
	}
	noDuplex := "*PPD-Adobe: \"4.3\"\n*OpenUI *PageSize: PickOne\n*DefaultPageSize: A4\n*PageSize A4: \"\"\n*CloseUI: *PageSize\n"
	if got := OneSidedFromPPD(ParsePPDSummary([]byte(noDuplex))); got != nil {
		t.Fatalf("PPD without Duplex: got %+v, want nil", got)
	}
}

func TestMockOneSidedRoundTrip(t *testing.T) {
	m := NewMockAdapter()
	find := func() *OneSidedSetting {
		printers, err := m.GetPrinters()
		if err != nil {
			t.Fatal(err)
		}
		for _, p := range printers {
			if p.Name == "Office_LaserJet_Pro" {
				return p.OneSided
			}
		}
		t.Fatal("Office_LaserJet_Pro not found")
		return nil
	}
	if s := find(); s == nil || s.Enabled {
		t.Fatalf("before: got %+v, want two-sided", s)
	}
	if err := m.SetPrinterOptions("Office_LaserJet_Pro", map[string]string{"Duplex": "None"}); err != nil {
		t.Fatal(err)
	}
	if s := find(); s == nil || !s.Enabled {
		t.Fatalf("after Duplex=None: got %+v, want one-sided", s)
	}
	if err := m.SetPrinterOptions("Office_LaserJet_Pro", map[string]string{"Duplex": "DuplexNoTumble"}); err != nil {
		t.Fatal(err)
	}
	if s := find(); s == nil || s.Enabled {
		t.Fatalf("after restore: got %+v, want two-sided", s)
	}
}
