package rateplans

import (
	"github.com/HGV/alpinebits"
	"github.com/HGV/alpinebits/internal/rules"
	rateplans201810 "github.com/HGV/alpinebits/v201810/rateplans"
)

// Validate checks the rules of AlpineBits 2020-10 §4.5 that the XSD cannot
// express: those of 2018-10, ISO 4217 currencies with their decimal digits,
// and at most one RatePlan per RatePlanCode.
func Validate(rq HotelRatePlanNotifRQ, caps []alpinebits.Capability) alpinebits.Errors {
	errs := rateplans201810.Validate(rq, caps)
	if rq.IsReset() {
		return errs
	}
	c := checker{rules.New(caps)}
	seen := make(map[string]bool)
	for i, plan := range rq.RatePlans.RatePlans {
		at := alpinebits.At("RatePlan", i)
		if code := plan.RatePlanCode; !rules.Blank(code) {
			if seen[code] {
				c.Invalid(at, "duplicate RatePlanCode %s", code)
			}
			seen[code] = true
		}
		if plan.CurrencyCode != "" {
			c.Currency(at, plan.CurrencyCode)
			c.amounts(at, plan)
		}
	}
	return append(errs, c.Errors()...)
}

type checker struct{ *rules.Checker }

// amounts checks that the amounts of plan are in its CurrencyCode (§4.5.1).
func (c *checker) amounts(at alpinebits.Path, plan RatePlan) {
	code := plan.CurrencyCode
	for j, r := range alpinebits.Items(plan.Rates) {
		rat := at.At("Rate", j)
		for k, b := range alpinebits.Items(r.BaseByGuestAmts) {
			bat := rat.At("BaseByGuestAmt", k)
			if b.CurrencyCode != "" && b.CurrencyCode != code {
				c.Invalid(bat, "CurrencyCode %s differs from RatePlan CurrencyCode %s", b.CurrencyCode, code)
			}
			c.Amount(bat, "AmountAfterTax", b.AmountAfterTax, code)
		}
		for k, a := range alpinebits.Items(r.AdditionalGuestAmounts) {
			if a.Amount != nil {
				c.Amount(rat.At("AdditionalGuestAmount", k), "Amount", *a.Amount, code)
			}
		}
	}
	for j, s := range alpinebits.Items(plan.Supplements) {
		if s.Amount != nil {
			c.Amount(at.At("Supplement", j), "Amount", *s.Amount, code)
		}
	}
}

// TruncateAmounts cuts the amounts of rq off after the decimal digits their
// CurrencyCode allows, and warns of each. ActionHotelRatePlanNotif runs it as
// its repair, so the router accepts such amounts where Validate would reject
// them.
func TruncateAmounts(rq *HotelRatePlanNotifRQ) []alpinebits.Warning {
	c := rules.New(nil)
	for i := range rq.RatePlans.RatePlans {
		plan := &rq.RatePlans.RatePlans[i]
		at := alpinebits.At("RatePlan", i)
		code := plan.CurrencyCode
		for j, r := range alpinebits.Items(plan.Rates) {
			rat := at.At("Rate", j)
			bs := alpinebits.Items(r.BaseByGuestAmts)
			for k := range bs {
				c.Truncate(rat.At("BaseByGuestAmt", k), "AmountAfterTax", &bs[k].AmountAfterTax, code)
			}
			for k, a := range alpinebits.Items(r.AdditionalGuestAmounts) {
				if a.Amount != nil {
					c.Truncate(rat.At("AdditionalGuestAmount", k), "Amount", a.Amount, code)
				}
			}
		}
		for j, s := range alpinebits.Items(plan.Supplements) {
			if s.Amount != nil {
				c.Truncate(at.At("Supplement", j), "Amount", s.Amount, code)
			}
		}
	}
	return c.Warnings()
}

// CheckInventory checks rq against what hotel has on record, as in 2018-10.
func CheckInventory(rq HotelRatePlanNotifRQ, hotel HotelInventory) alpinebits.Errors {
	return rateplans201810.CheckInventory(rq, hotel)
}
