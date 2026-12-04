// Package rateplans holds the AlpineBits 2026-10 RatePlans messages
// (OTA_HotelRatePlanNotif, §4.4). Their structure is unchanged from 2024-10, so
// the types are aliases; RatePlanNotifType is New again, and pets have their own
// values.
package rateplans

import rateplans202410 "github.com/HGV/alpinebits/v202410/rateplans"

type (
	HotelRatePlanNotifRQ  = rateplans202410.HotelRatePlanNotifRQ
	HotelRatePlanNotifRS  = rateplans202410.HotelRatePlanNotifRS
	UniqueIDType          = rateplans202410.UniqueIDType
	Instance              = rateplans202410.Instance
	UniqueID              = rateplans202410.UniqueID
	RatePlans             = rateplans202410.RatePlans
	RatePlanNotifType     = rateplans202410.RatePlanNotifType
	RatePlanType          = rateplans202410.RatePlanType
	RatePlan              = rateplans202410.RatePlan
	Brackets              = rateplans202410.Brackets
	CodeContext           = rateplans202410.CodeContext
	BookingRule           = rateplans202410.BookingRule
	TimeUnit              = rateplans202410.TimeUnit
	MinMaxMessageType     = rateplans202410.MinMaxMessageType
	LengthOfStay          = rateplans202410.LengthOfStay
	DOWRestrictions       = rateplans202410.DOWRestrictions
	DaysOfWeek            = rateplans202410.DaysOfWeek
	Status                = rateplans202410.Status
	Restriction           = rateplans202410.Restriction
	RestrictionStatus     = rateplans202410.RestrictionStatus
	Rate                  = rateplans202410.Rate
	BaseByGuestAmtType    = rateplans202410.BaseByGuestAmtType
	BaseByGuestAmt        = rateplans202410.BaseByGuestAmt
	AdditionalGuestAmount = rateplans202410.AdditionalGuestAmount
	MealPlanCode          = rateplans202410.MealPlanCode
	MealsIncluded         = rateplans202410.MealsIncluded
	InvType               = rateplans202410.InvType
	ChargeTypeCode        = rateplans202410.ChargeTypeCode
	Supplement            = rateplans202410.Supplement
	PrerequisiteInvType   = rateplans202410.PrerequisiteInvType
	PrerequisiteInventory = rateplans202410.PrerequisiteInventory
	Offer                 = rateplans202410.Offer
	OfferRules            = rateplans202410.OfferRules
	OfferRule             = rateplans202410.OfferRule
	AgeQualifyingCode     = rateplans202410.AgeQualifyingCode
	Occupancy             = rateplans202410.Occupancy
	Guest                 = rateplans202410.Guest
	Discount              = rateplans202410.Discount
	DescriptionName       = rateplans202410.DescriptionName
	Description           = rateplans202410.Description
	Image                 = rateplans202410.Image
	Category              = rateplans202410.Category
	HotelInventory        = rateplans202410.HotelInventory
)

const (
	UniqueIDTypeReference = rateplans202410.UniqueIDTypeReference
	InstanceCompleteSet   = rateplans202410.InstanceCompleteSet

	RatePlanNotifTypeOverlay = rateplans202410.RatePlanNotifTypeOverlay
	RatePlanNotifTypeNew     = rateplans202410.RatePlanNotifTypeNew
	RatePlanNotifTypeRemove  = rateplans202410.RatePlanNotifTypeRemove

	RatePlanTypePromotional = rateplans202410.RatePlanTypePromotional
	CodeContextRoomType     = rateplans202410.CodeContextRoomType
	TimeUnitDay             = rateplans202410.TimeUnitDay

	MinMaxMessageTypeSetMinLOS         = rateplans202410.MinMaxMessageTypeSetMinLOS
	MinMaxMessageTypeSetForwardMinStay = rateplans202410.MinMaxMessageTypeSetForwardMinStay
	MinMaxMessageTypeSetMaxLOS         = rateplans202410.MinMaxMessageTypeSetMaxLOS
	MinMaxMessageTypeSetForwardMaxStay = rateplans202410.MinMaxMessageTypeSetForwardMaxStay

	StatusOpen        = rateplans202410.StatusOpen
	StatusClose       = rateplans202410.StatusClose
	RestrictionMaster = rateplans202410.RestrictionMaster

	BaseByGuestAmtTypePerPerson = rateplans202410.BaseByGuestAmtTypePerPerson
	BaseByGuestAmtTypePerRoom   = rateplans202410.BaseByGuestAmtTypePerRoom

	MealPlanCodeAllInclusive    = rateplans202410.MealPlanCodeAllInclusive
	MealPlanCodeBedAndBreakfast = rateplans202410.MealPlanCodeBedAndBreakfast
	MealPlanCodeFullBoard       = rateplans202410.MealPlanCodeFullBoard
	MealPlanCodeHalfBoard       = rateplans202410.MealPlanCodeHalfBoard
	MealPlanCodeRoomOnly        = rateplans202410.MealPlanCodeRoomOnly

	InvTypeExtra = rateplans202410.InvTypeExtra

	ChargeTypeCodeDaily             = rateplans202410.ChargeTypeCodeDaily
	ChargeTypeCodePerRoomPerStay    = rateplans202410.ChargeTypeCodePerRoomPerStay
	ChargeTypeCodePerRoomPerNight   = rateplans202410.ChargeTypeCodePerRoomPerNight
	ChargeTypeCodePerPersonPerStay  = rateplans202410.ChargeTypeCodePerPersonPerStay
	ChargeTypeCodePerPersonPerNight = rateplans202410.ChargeTypeCodePerPersonPerNight
	ChargeTypeCodeItem              = rateplans202410.ChargeTypeCodeItem

	PrerequisiteInvTypeAlpineBitsDOW = rateplans202410.PrerequisiteInvTypeAlpineBitsDOW
	PrerequisiteInvTypeRoomType      = rateplans202410.PrerequisiteInvTypeRoomType

	AgeQualifyingCodeChild = rateplans202410.AgeQualifyingCodeChild
	AgeQualifyingCodeAdult = rateplans202410.AgeQualifyingCodeAdult

	DescriptionNameTitle       = rateplans202410.DescriptionNameTitle
	DescriptionNameIntro       = rateplans202410.DescriptionNameIntro
	DescriptionNameDescription = rateplans202410.DescriptionNameDescription
	DescriptionNameGallery     = rateplans202410.DescriptionNameGallery
	DescriptionNameCodelist    = rateplans202410.DescriptionNameCodelist

	// CodeContextAlpineBitsPets marks the BookingRule allowing or forbidding pets;
	// its Code is ANY.
	CodeContextAlpineBitsPets CodeContext = "ALPINEBITS-PETS"

	// InvTypeAlpineBits replaces ALPINEBITSEXTRA; InvTypeAlpineBitsPets marks
	// pets' supplements.
	InvTypeAlpineBits     InvType = "ALPINEBITS"
	InvTypeAlpineBitsPets InvType = "ALPINEBITS-PETS"
)
