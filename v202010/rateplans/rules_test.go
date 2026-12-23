package rateplans

import (
	"encoding/xml"
	"os"
	"reflect"
	"slices"
	"testing"

	"github.com/HGV/alpinebits"
	"github.com/HGV/alpinebits/internal/rulestest"
)

var allCaps = []alpinebits.Capability{
	CapabilityAcceptArrivalDOW, CapabilityAcceptDepartureDOW,
	CapabilityAcceptRatePlanBookingRule, CapabilityAcceptRatePlanRoomTypeBookingRule, CapabilityAcceptRatePlanMixedBookingRule,
	CapabilityAcceptSupplements, CapabilityAcceptFreeNightsOffers, CapabilityAcceptFamilyOffers, CapabilityAcceptOverlay,
	CapabilityAcceptRatePlanJoin, CapabilityAcceptOfferRuleBookingOffset, CapabilityAcceptOfferRuleDOWLOS,
}

// sample is the official RatePlans sample, which 2020-10 kept from 2018-10.
func sample(t *testing.T) HotelRatePlanNotifRQ {
	t.Helper()
	b, err := os.ReadFile("../../v201810/rateplans/testdata/RatePlans-OTA_HotelRatePlanNotifRQ.xml")
	if err != nil {
		t.Fatal(err)
	}
	var rq HotelRatePlanNotifRQ
	if err := xml.Unmarshal(b, &rq); err != nil {
		t.Fatal(err)
	}
	return rq
}

func TestValidateSample(t *testing.T) {
	rulestest.Expect(t, Validate(sample(t), allCaps), nil)
}

func TestValidateKeeps201810Rules(t *testing.T) {
	rq := sample(t)
	rq.RatePlans.RatePlans[0].RatePlanCode = " "
	rulestest.Expect(t, Validate(rq, allCaps), []string{"RatePlan[0]: RatePlanCode required"})
}

func TestValidateCurrency(t *testing.T) {
	tests := []struct {
		name   string
		change func(p *RatePlan)
		want   []string
	}{
		{"other ISO 4217 currency", func(p *RatePlan) { p.CurrencyCode = "CHF" }, nil},
		{"not ISO 4217", func(p *RatePlan) { p.CurrencyCode = "EUX" }, []string{
			"RatePlan[0]: CurrencyCode EUX is not an ISO 4217 code",
		}},
		{"amounts with too many decimal digits", func(p *RatePlan) { p.CurrencyCode = "JPY" }, []string{
			"RatePlan[0].Rate[1].AdditionalGuestAmount[0]: Amount has more than 0 decimal digits for JPY",
			"RatePlan[0].Rate[1].AdditionalGuestAmount[2]: Amount has more than 0 decimal digits for JPY",
			"RatePlan[0].Rate[1].AdditionalGuestAmount[4]: Amount has more than 0 decimal digits for JPY",
		}},
		{"BaseByGuestAmt", func(p *RatePlan) {
			b := &(*(*p.Rates)[1].BaseByGuestAmts)[0]
			b.CurrencyCode, b.AmountAfterTax = "CHF", 106.001
		}, []string{
			"RatePlan[0].Rate[1].BaseByGuestAmt[0]: CurrencyCode CHF differs from RatePlan CurrencyCode EUR",
			"RatePlan[0].Rate[1].BaseByGuestAmt[0]: AmountAfterTax has more than 2 decimal digits for EUR",
		}},
		{"Supplement", func(p *RatePlan) { (*p.Supplements)[1].Amount = new(alpinebits.Decimal(20.005)) }, []string{
			"RatePlan[0].Supplement[1]: Amount has more than 2 decimal digits for EUR",
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rq := sample(t)
			tt.change(&rq.RatePlans.RatePlans[0])
			rulestest.Expect(t, Validate(rq, allCaps), tt.want)
		})
	}
}

func TestTruncateAmounts(t *testing.T) {
	rq := sample(t)
	p := &rq.RatePlans.RatePlans[0]
	(*(*p.Rates)[1].BaseByGuestAmts)[0].AmountAfterTax = 106.001
	(*p.Supplements)[1].Amount = new(alpinebits.Decimal(20.005))

	var got []string
	for _, w := range TruncateAmounts(&rq) {
		got = append(got, w.Message)
	}
	want := []string{
		"RatePlan[0].Rate[1].BaseByGuestAmt[0]: AmountAfterTax 106.001 has more than 2 decimal digits for EUR, truncated to 106",
		"RatePlan[0].Supplement[1]: Amount 20.005 has more than 2 decimal digits for EUR, truncated to 20",
	}
	if !slices.Equal(got, want) {
		t.Errorf("warnings\n%q\nwant\n%q", got, want)
	}
	if a := (*(*p.Rates)[1].BaseByGuestAmts)[0].AmountAfterTax; a != 106 {
		t.Errorf("AmountAfterTax %v, want 106", a)
	}
	if a := *(*p.Supplements)[1].Amount; a != 20 {
		t.Errorf("Supplement Amount %v, want 20", a)
	}
	rulestest.Expect(t, Validate(rq, allCaps), nil)

	t.Run("in the digits of the currency", func(t *testing.T) {
		rq := sample(t)
		rq.RatePlans.RatePlans[0].CurrencyCode = "JPY"
		var got []string
		for _, w := range TruncateAmounts(&rq) {
			got = append(got, w.Message)
		}
		want := []string{
			"RatePlan[0].Rate[1].AdditionalGuestAmount[0]: Amount 76.8 has more than 0 decimal digits for JPY, truncated to 76",
			"RatePlan[0].Rate[1].AdditionalGuestAmount[2]: Amount 38.4 has more than 0 decimal digits for JPY, truncated to 38",
			"RatePlan[0].Rate[1].AdditionalGuestAmount[4]: Amount 67.2 has more than 0 decimal digits for JPY, truncated to 67",
		}
		if !slices.Equal(got, want) {
			t.Errorf("warnings\n%q\nwant\n%q", got, want)
		}
	})

	t.Run("nothing to truncate", func(t *testing.T) {
		rq := sample(t)
		if ws := TruncateAmounts(&rq); ws != nil {
			t.Errorf("got %v", ws)
		}
		if !reflect.DeepEqual(rq, sample(t)) {
			t.Error("rq changed")
		}
	})
}

func TestValidateOneRatePlanPerCode(t *testing.T) {
	remove := func(code string) RatePlan {
		return RatePlan{RatePlanNotifType: RatePlanNotifTypeRemove, CurrencyCode: "EUR", RatePlanCode: code}
	}
	rq := HotelRatePlanNotifRQ{RatePlans: RatePlans{HotelCode: "123", RatePlans: []RatePlan{remove("A"), remove("B"), remove("A")}}}
	rulestest.Expect(t, Validate(rq, allCaps), []string{"RatePlan[2]: duplicate RatePlanCode A"})
}
