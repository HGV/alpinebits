package v202010

import (
	"context"
	"encoding/xml"
	"net/http/httptest"
	"os"
	"testing"

	"github.com/HGV/alpinebits"
	"github.com/HGV/alpinebits/v202010/rateplans"
)

// TestRatePlanNotifTruncatesAmounts sends an amount beyond cents through the
// router, whose response must pass the XSD with its warning.
func TestRatePlanNotifTruncatesAmounts(t *testing.T) {
	rq := readSample[rateplans.HotelRatePlanNotifRQ](t, "../v201810/rateplans/testdata/RatePlans-OTA_HotelRatePlanNotifRQ.xml")
	amount := func(rq rateplans.HotelRatePlanNotifRQ) alpinebits.Decimal {
		return (*(*rq.RatePlans.RatePlans[0].Rates)[1].BaseByGuestAmts)[0].AmountAfterTax
	}
	(*(*rq.RatePlans.RatePlans[0].Rates)[1].BaseByGuestAmts)[0].AmountAfterTax = 106.001

	var got alpinebits.Decimal
	r := alpinebits.NewRouter().Handle(ActionHotelRatePlanNotif,
		func(_ context.Context, r alpinebits.Request[rateplans.HotelRatePlanNotifRQ]) (rateplans.HotelRatePlanNotifRS, error) {
			got = amount(r.Data)
			return rateplans.HotelRatePlanNotifRS{Response: alpinebits.OK()}, nil
		}, alpinebits.WithCapabilities(ratePlansCaps...))
	srv := httptest.NewServer(r)
	defer srv.Close()

	rs, err := alpinebits.NewClient(srv.URL, "user", "secret", Version).Send(t.Context(), ActionHotelRatePlanNotif, rq)
	if err != nil {
		t.Fatal(err)
	}
	if got != 106 {
		t.Errorf("handler got AmountAfterTax %v, want 106", got)
	}
	want := "RatePlan[0].Rate[1].BaseByGuestAmt[0]: AmountAfterTax 106.001 has more than 2 decimal digits for EUR, truncated to 106"
	if rs.Success == nil || rs.Warnings == nil || len(*rs.Warnings) != 1 || (*rs.Warnings)[0].Message != want || (*rs.Warnings)[0].Type != alpinebits.ErrTypeAdvisory {
		t.Errorf("got %+v, want Success and the advisory warning %q", rs.Response, want)
	}
	if amount(rq) != 106.001 {
		t.Errorf("the client's request changed")
	}
}

var ratePlansCaps = []alpinebits.Capability{
	rateplans.CapabilityAcceptArrivalDOW, rateplans.CapabilityAcceptDepartureDOW,
	rateplans.CapabilityAcceptRatePlanBookingRule, rateplans.CapabilityAcceptRatePlanRoomTypeBookingRule,
	rateplans.CapabilityAcceptRatePlanMixedBookingRule, rateplans.CapabilityAcceptSupplements,
	rateplans.CapabilityAcceptFreeNightsOffers, rateplans.CapabilityAcceptFamilyOffers,
	rateplans.CapabilityAcceptOverlay, rateplans.CapabilityAcceptRatePlanJoin,
	rateplans.CapabilityAcceptOfferRuleBookingOffset, rateplans.CapabilityAcceptOfferRuleDOWLOS,
}

func readSample[T any](t *testing.T, path string) T {
	t.Helper()
	b, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	var v T
	if err := xml.Unmarshal(b, &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func TestRatePlanTypesRoundTrip(t *testing.T) {
	// 2020-10 kept the 2018-10 sample, which is in EUR.
	rq := readSample[rateplans.HotelRatePlanNotifRQ](t, "../v201810/rateplans/testdata/RatePlans-OTA_HotelRatePlanNotifRQ.xml")
	p := &rq.RatePlans.RatePlans[0]
	p.CurrencyCode = "CHF"
	(*(*p.Rates)[1].BaseByGuestAmts)[0].CurrencyCode = "CHF"
	if errs := rateplans.Validate(rq, ratePlansCaps); errs != nil {
		t.Fatalf("rules: %v", errs)
	}
	roundTrip(t, rq)

	for _, name := range []string{"success", "advisory", "warning", "error"} {
		t.Run("RS "+name, func(t *testing.T) {
			roundTrip(t, readSample[rateplans.HotelRatePlanNotifRS](t, "rateplans/testdata/RatePlans-OTA_HotelRatePlanNotifRS-"+name+".xml"))
		})
	}
}
