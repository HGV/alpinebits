package rateplans

import (
	"encoding/xml"
	"os"
	"strings"
	"testing"

	"github.com/HGV/alpinebits"
	"github.com/HGV/alpinebits/internal/rulestest"
	rateplans202410 "github.com/HGV/alpinebits/v202410/rateplans"
	"github.com/HGV/x/timex"
)

var allCaps = []alpinebits.Capability{
	CapabilityAcceptArrivalDOW, CapabilityAcceptDepartureDOW,
	CapabilityAcceptRatePlanBookingRule, CapabilityAcceptRatePlanRoomTypeBookingRule, CapabilityAcceptRatePlanMixedBookingRule,
	CapabilityAcceptSupplements, CapabilityAcceptFreeNightsOffers, CapabilityAcceptFamilyOffers, CapabilityAcceptOverlay,
	CapabilityAcceptRatePlanJoin, CapabilityAcceptOfferRuleBookingOffset, CapabilityAcceptOfferRuleDOWLOS, CapabilityAcceptFull,
}

func date(s string) *timex.Date {
	d, err := timex.ParseDate(s)
	if err != nil {
		panic(err)
	}
	return &d
}

// sample is the official 2018-10 sample: one New rate plan with a static and
// a date depending rate and supplement.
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

// The checks 2026-10 copied from 2024-10 must report what 2024-10 reports.
func TestRulesMatch202410(t *testing.T) {
	plan := func(rq *HotelRatePlanNotifRQ) *RatePlan { return &rq.RatePlans.RatePlans[0] }
	tests := []struct {
		name   string
		change func(rq *HotelRatePlanNotifRQ)
	}{
		{"CompleteSet", func(rq *HotelRatePlanNotifRQ) {
			rq.UniqueID = &UniqueID{Type: UniqueIDTypeReference, ID: "1", Instance: InstanceCompleteSet}
			rq.RatePlans.RatePlans = append(rq.RatePlans.RatePlans, RatePlan{RatePlanCode: " "})
		}},
		{"second RatePlan", func(rq *HotelRatePlanNotifRQ) {
			rq.RatePlans.RatePlans = append(rq.RatePlans.RatePlans,
				RatePlan{RatePlanNotifType: RatePlanNotifTypeRemove, RatePlanCode: plan(rq).RatePlanCode, RatePlanID: "1"})
		}},
		{"RatePlan attributes", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			p.RatePlanCode, p.CurrencyCode, p.RatePlanCategory = " ", "", "x"
		}},
		{"no RatePlanNotifType", func(rq *HotelRatePlanNotifRQ) { plan(rq).RatePlanNotifType = "" }},
		{"Remove with content", func(rq *HotelRatePlanNotifRQ) { plan(rq).RatePlanNotifType = RatePlanNotifTypeRemove }},
		// No Overlay: 2026-10 requires the static Rate 2024-10 forbids there.
		{"BookingRules", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			*p.BookingRules = append(*p.BookingRules,
				BookingRule{Start: date("2014-04-17"), End: date("2014-05-01"),
					LengthsOfStay: &[]LengthOfStay{
						{Time: 0, TimeUnit: TimeUnitDay, MinMaxMessageType: MinMaxMessageTypeSetMinLOS},
						{Time: 1, TimeUnit: TimeUnitDay, MinMaxMessageType: MinMaxMessageTypeSetMinLOS},
					},
					RestrictionStatus: &RestrictionStatus{Status: StatusClose}},
				BookingRule{Code: "double", Start: date("2014-03-02"), End: date("2014-03-01")})
		}},
		{"minimum above maximum stay", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			*p.BookingRules = append(*p.BookingRules, BookingRule{Start: date("2030-01-01"), End: date("2030-01-31"),
				LengthsOfStay: &[]LengthOfStay{
					{Time: 5, TimeUnit: TimeUnitDay, MinMaxMessageType: MinMaxMessageTypeSetMinLOS},
					{Time: 3, TimeUnit: TimeUnitDay, MinMaxMessageType: MinMaxMessageTypeSetMaxLOS},
				}})
		}},
		{"overlapping child ages", func(rq *HotelRatePlanNotifRQ) {
			(*plan(rq).Rates)[1].AdditionalGuestAmounts = &[]AdditionalGuestAmount{
				{AgeQualifyingCode: AgeQualifyingCodeChild, MaxAge: 6, Amount: new(alpinebits.Decimal(10))},
				{AgeQualifyingCode: AgeQualifyingCodeChild, MinAge: 3, Amount: new(alpinebits.Decimal(10))},
			}
		}},
		{"child ages outside the brackets", func(rq *HotelRatePlanNotifRQ) {
			occ := (*plan(rq).Offers)[0].OfferRules.OfferRule.Occupancies
			occ[0].MinAge, occ[1].MinAge, occ[1].MaxAge = 12, 4, 10
		}},
		{"children not allowed", func(rq *HotelRatePlanNotifRQ) {
			r := (*plan(rq).Offers)[0].OfferRules.OfferRule
			r.Occupancies = r.Occupancies[:1]
		}},
		{"no static Rate", func(rq *HotelRatePlanNotifRQ) { p := plan(rq); *p.Rates = (*p.Rates)[1:] }},
		{"static Rate", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			r := &(*p.Rates)[0]
			r.MealsIncluded, r.RateTimeUnit = nil, ""
			second := *r
			second.BaseByGuestAmts = nil
			r.BaseByGuestAmts = &[]BaseByGuestAmt{{Type: BaseByGuestAmtTypePerPerson, NumberOfGuests: 2}}
			*p.Rates = append(*p.Rates, second)
		}},
		{"date depending Rate", func(rq *HotelRatePlanNotifRQ) {
			r := &(*plan(rq).Rates)[1]
			r.InvTypeCode, r.End = " ", nil
			two := BaseByGuestAmt{NumberOfGuests: 2, AgeQualifyingCode: AgeQualifyingCodeAdult, AmountAfterTax: 96}
			usd := two
			usd.CurrencyCode = "USD"
			r.BaseByGuestAmts = &[]BaseByGuestAmt{{}, two, usd}
			r.AdditionalGuestAmounts = &[]AdditionalGuestAmount{
				{AgeQualifyingCode: 8}, {AgeQualifyingCode: 7, Amount: new(alpinebits.Decimal(1.5555))},
				{AgeQualifyingCode: AgeQualifyingCodeAdult, Amount: new(alpinebits.Decimal(1)), MinAge: 5, MaxAge: 3},
				{AgeQualifyingCode: AgeQualifyingCodeAdult, Amount: new(alpinebits.Decimal(1))},
			}
		}},
		{"overlapping Rates", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			r := (*p.Rates)[1]
			r.Start, r.End, r.BaseByGuestAmts = date("2014-03-08"), date("2014-03-10"), nil
			*p.Rates = append(*p.Rates, r)
		}},
		{"static Supplement", func(rq *HotelRatePlanNotifRQ) {
			s := &(*plan(rq).Supplements)[0]
			s.AddToBasicRateIndicator, s.MandatoryIndicator, s.ChargeTypeCode, s.Amount = false, nil, "", new(alpinebits.Decimal(1.0))
			s.PrerequisiteInventory = &PrerequisiteInventory{InvType: PrerequisiteInvTypeAlpineBitsDOW, InvCode: "1100002"}
		}},
		{"date depending Supplement", func(rq *HotelRatePlanNotifRQ) {
			s := &(*plan(rq).Supplements)[1]
			s.InvCode, s.End, s.ChargeTypeCode = " ", nil, ChargeTypeCodeDaily
			s.PrerequisiteInventory = &PrerequisiteInventory{InvType: PrerequisiteInvTypeAlpineBitsDOW, InvCode: "1111111"}
		}},
		{"static Supplements per InvCode", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			static := (*p.Supplements)[0]
			static.InvCode = "X"
			other := static
			other.PrerequisiteInventory = &PrerequisiteInventory{InvType: PrerequisiteInvTypeRoomType, InvCode: " "}
			other.ChargeTypeCode = "12" // dropped in 2022-10, still in the XSD
			p.Supplements = &[]Supplement{(*p.Supplements)[1], static, other}
		}},
		{"no Offer and Description", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			p.Offers, p.Descriptions = nil, nil
		}},
		{"first Offer", func(rq *HotelRatePlanNotifRQ) {
			o := &(*plan(rq).Offers)[0]
			o.Discount = &Discount{Percent: 100}
			o.OfferRules.OfferRule.Occupancies = []Occupancy{
				{AgeQualifyingCode: AgeQualifyingCodeAdult, MinAge: 19}, {AgeQualifyingCode: AgeQualifyingCodeAdult},
				{AgeQualifyingCode: AgeQualifyingCodeChild, MinAge: 5, MaxAge: 3, MaxOccupancy: 100}, {AgeQualifyingCode: AgeQualifyingCodeChild},
			}
		}},
		{"no adult Occupancy", func(rq *HotelRatePlanNotifRQ) {
			(*plan(rq).Offers)[0].OfferRules.OfferRule.Occupancies = []Occupancy{{AgeQualifyingCode: AgeQualifyingCodeChild}}
		}},
		{"Offers without OfferRule and Discount", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			(*p.Offers)[0].OfferRules = nil
			*p.Offers = append(*p.Offers, Offer{})
		}},
		{"family offers", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			(*p.Offers)[0].OfferRules.OfferRule.Occupancies = []Occupancy{{AgeQualifyingCode: AgeQualifyingCodeAdult}, {AgeQualifyingCode: AgeQualifyingCodeChild}}
			family := Offer{Discount: &Discount{Percent: 50, NightsRequired: 1}, Guests: &[]Guest{{AgeQualifyingCode: AgeQualifyingCodeAdult}}}
			*p.Offers = append(*p.Offers, family, family)
		}},
		{"free nights offers", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			(*p.Rates)[0].UnitMultiplier = 7
			*p.Offers = append(*p.Offers,
				Offer{Discount: &Discount{Percent: 100, NightsRequired: 2, NightsDiscounted: 3}},
				Offer{Discount: &Discount{Percent: 100, NightsRequired: 2}},
				Offer{Discount: &Discount{Percent: 100, NightsRequired: 3, NightsDiscounted: 1, DiscountPattern: "111"}})
		}},
		{"Descriptions", func(rq *HotelRatePlanNotifRQ) {
			p := plan(rq)
			p.Descriptions = append(p.Descriptions, p.Descriptions[0], Description{Name: DescriptionNameIntro, Texts: []alpinebits.Text{{TextFormat: alpinebits.TextFormatHTML, Value: "x"}}})
		}},
		{"currency", func(rq *HotelRatePlanNotifRQ) { plan(rq).CurrencyCode = "EUX" }},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rq := sample(t)
			tt.change(&rq)
			var want []string
			for _, e := range rateplans202410.Validate(rq, allCaps) {
				// 2026-10 names New again where 2024-10 names Full.
				want = append(want, strings.ReplaceAll(e.Message, "RatePlanNotifType Full", "RatePlanNotifType New"))
			}
			if len(want) == 0 {
				t.Fatal("2024-10 reports no errors")
			}
			rulestest.Expect(t, Validate(rq, allCaps), want)
		})
	}
}

func petsRule(start, end string, status Status) BookingRule {
	return BookingRule{
		CodeContext: CodeContextAlpineBitsPets, Code: "ANY", Start: date(start), End: date(end),
		RestrictionStatus: &RestrictionStatus{Restriction: RestrictionMaster, Status: status},
	}
}

func TestValidate2026Changes(t *testing.T) {
	rulestest.Expect(t, Validate(sample(t), allCaps[:12]), []string{"RatePlan[0]: RatePlanNotifType New not supported"})

	overlay := sample(t)
	o := &overlay.RatePlans.RatePlans[0]
	o.RatePlanNotifType = RatePlanNotifTypeOverlay
	rulestest.Expect(t, Validate(overlay, allCaps), []string{
		"RatePlan[0].Supplement[0]: static Supplement only allowed with RatePlanNotifType New",
		"RatePlan[0]: Offers only allowed with RatePlanNotifType New",
	})
	*o.Rates, o.Supplements, o.Offers = (*o.Rates)[1:], nil, nil
	rulestest.Expect(t, Validate(overlay, allCaps), []string{"RatePlan[0]: static Rate required"})

	pets := sample(t)
	p := &pets.RatePlans.RatePlans[0]
	*p.BookingRules = append(*p.BookingRules,
		petsRule("2014-03-01", "2014-03-31", StatusClose),
		petsRule("2014-04-01", "2014-04-30", StatusOpen))
	rulestest.Expect(t, Validate(pets, allCaps), nil)
	rulestest.Expect(t, CheckInventory(pets, HotelInventory{Categories: map[string]Category{"double": {StandardOccupancy: 2}}}), nil)

	dog := BookingRule{CodeContext: CodeContextAlpineBitsPets, Code: "DOG", Start: date("2014-01-01"), End: date("2014-01-31"),
		LengthsOfStay: &[]LengthOfStay{{Time: 7, TimeUnit: TimeUnitDay, MinMaxMessageType: MinMaxMessageTypeSetMinLOS}}}
	*p.BookingRules = append(*p.BookingRules, dog, petsRule("2014-04-15", "2014-05-15", StatusOpen))
	rulestest.Expect(t, Validate(pets, allCaps), []string{
		"RatePlan[0].BookingRule[3]: Code must be ANY in a pets' BookingRule",
		"RatePlan[0].BookingRule[3]: pets' BookingRule allows only RestrictionStatus",
		"RatePlan[0].BookingRule[3]: pets' BookingRule requires RestrictionStatus with Restriction Master and Status",
		"RatePlan[0].BookingRule[4]: overlaps BookingRule[2]",
	})
}

// An alternative version of a master rate plan takes the offers and
// descriptions of its master, so it needs none of its own; a master does.
func TestValidateAlternativeRatePlan(t *testing.T) {
	rq := sample(t)
	p := &rq.RatePlans.RatePlans[0]
	p.RatePlanID, p.RatePlanQualifier = "M", new(false)
	p.Offers, p.Descriptions = nil, nil
	rulestest.Expect(t, Validate(rq, allCaps), nil)

	p.RatePlanQualifier = new(true)
	rulestest.Expect(t, Validate(rq, allCaps), []string{
		"RatePlan[0]: Offer required",
		"RatePlan[0]: Description required",
	})
}

// An empty BookingRule deletes the booking rules of its period (§4.4.3), but
// must have Start and End like any other (§4.4.1). 2026-10 keeps the static
// Rate in an Overlay, so the case is not in TestRulesMatch.
func TestValidateEmptyBookingRule(t *testing.T) {
	rq := sample(t)
	p := &rq.RatePlans.RatePlans[0]
	p.RatePlanNotifType = RatePlanNotifTypeOverlay
	*p.Rates, p.Supplements, p.Offers, p.Descriptions = (*p.Rates)[:1], nil, nil, nil
	*p.BookingRules = []BookingRule{{Start: date("2030-01-01"), End: date("2030-01-31")}}
	rulestest.Expect(t, Validate(rq, allCaps), nil)

	*p.BookingRules = []BookingRule{{}}
	rulestest.Expect(t, Validate(rq, allCaps), []string{"RatePlan[0].BookingRule[0]: Start and End required"})
}

// §4.5.3 does not forbid RatePlanID and RatePlanQualifier with Overlay or Remove.
func TestValidateRatePlanJoinNotifType(t *testing.T) {
	join := func(notif RatePlanNotifType) HotelRatePlanNotifRQ {
		return HotelRatePlanNotifRQ{RatePlans: RatePlans{HotelCode: "123", RatePlans: []RatePlan{{
			RatePlanNotifType: notif, CurrencyCode: "EUR", RatePlanCode: "M-UF",
			RatePlanID: "M", RatePlanQualifier: new(true),
		}}}}
	}
	// 2026-10 keeps the static Rate in an Overlay.
	overlay := sample(t)
	o := &overlay.RatePlans.RatePlans[0]
	o.RatePlanNotifType = RatePlanNotifTypeOverlay
	*o.Rates, o.BookingRules, o.Supplements, o.Offers, o.Descriptions = (*o.Rates)[:1], nil, nil, nil, nil
	o.RatePlanID, o.RatePlanQualifier = "M", new(true)
	rulestest.Expect(t, Validate(overlay, allCaps), nil)
	rulestest.Expect(t, Validate(join(RatePlanNotifTypeRemove), allCaps), nil)
}
