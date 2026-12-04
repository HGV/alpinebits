// Package rateplans holds the AlpineBits 2020-10 RatePlans messages
// (OTA_HotelRatePlanNotif, §4.5). Their structure is unchanged from 2018-10,
// so the types are aliases; CurrencyCode is no longer fixed to EUR.
package rateplans

import rateplans201810 "github.com/HGV/alpinebits/v201810/rateplans"

type (
	HotelRatePlanNotifRQ  = rateplans201810.HotelRatePlanNotifRQ
	HotelRatePlanNotifRS  = rateplans201810.HotelRatePlanNotifRS
	UniqueIDType          = rateplans201810.UniqueIDType
	Instance              = rateplans201810.Instance
	UniqueID              = rateplans201810.UniqueID
	RatePlans             = rateplans201810.RatePlans
	RatePlanNotifType     = rateplans201810.RatePlanNotifType
	RatePlanType          = rateplans201810.RatePlanType
	RatePlan              = rateplans201810.RatePlan
	Brackets              = rateplans201810.Brackets
	CodeContext           = rateplans201810.CodeContext
	BookingRule           = rateplans201810.BookingRule
	TimeUnit              = rateplans201810.TimeUnit
	MinMaxMessageType     = rateplans201810.MinMaxMessageType
	LengthOfStay          = rateplans201810.LengthOfStay
	DOWRestrictions       = rateplans201810.DOWRestrictions
	DaysOfWeek            = rateplans201810.DaysOfWeek
	Status                = rateplans201810.Status
	Restriction           = rateplans201810.Restriction
	RestrictionStatus     = rateplans201810.RestrictionStatus
	Rate                  = rateplans201810.Rate
	BaseByGuestAmtType    = rateplans201810.BaseByGuestAmtType
	BaseByGuestAmt        = rateplans201810.BaseByGuestAmt
	AdditionalGuestAmount = rateplans201810.AdditionalGuestAmount
	MealPlanCode          = rateplans201810.MealPlanCode
	MealsIncluded         = rateplans201810.MealsIncluded
	InvType               = rateplans201810.InvType
	ChargeTypeCode        = rateplans201810.ChargeTypeCode
	Supplement            = rateplans201810.Supplement
	PrerequisiteInvType   = rateplans201810.PrerequisiteInvType
	PrerequisiteInventory = rateplans201810.PrerequisiteInventory
	Offer                 = rateplans201810.Offer
	OfferRules            = rateplans201810.OfferRules
	OfferRule             = rateplans201810.OfferRule
	AgeQualifyingCode     = rateplans201810.AgeQualifyingCode
	Occupancy             = rateplans201810.Occupancy
	Guest                 = rateplans201810.Guest
	Discount              = rateplans201810.Discount
	DescriptionName       = rateplans201810.DescriptionName
	Description           = rateplans201810.Description
	Image                 = rateplans201810.Image
	Category              = rateplans201810.Category
	HotelInventory        = rateplans201810.HotelInventory
)

const (
	UniqueIDTypeReference = rateplans201810.UniqueIDTypeReference
	InstanceCompleteSet   = rateplans201810.InstanceCompleteSet

	RatePlanNotifTypeOverlay = rateplans201810.RatePlanNotifTypeOverlay
	RatePlanNotifTypeNew     = rateplans201810.RatePlanNotifTypeNew
	RatePlanNotifTypeRemove  = rateplans201810.RatePlanNotifTypeRemove

	RatePlanTypePromotional = rateplans201810.RatePlanTypePromotional
	CodeContextRoomType     = rateplans201810.CodeContextRoomType
	TimeUnitDay             = rateplans201810.TimeUnitDay

	MinMaxMessageTypeSetMinLOS         = rateplans201810.MinMaxMessageTypeSetMinLOS
	MinMaxMessageTypeSetForwardMinStay = rateplans201810.MinMaxMessageTypeSetForwardMinStay
	MinMaxMessageTypeSetMaxLOS         = rateplans201810.MinMaxMessageTypeSetMaxLOS
	MinMaxMessageTypeSetForwardMaxStay = rateplans201810.MinMaxMessageTypeSetForwardMaxStay

	StatusOpen        = rateplans201810.StatusOpen
	StatusClose       = rateplans201810.StatusClose
	RestrictionMaster = rateplans201810.RestrictionMaster

	BaseByGuestAmtTypePerPerson = rateplans201810.BaseByGuestAmtTypePerPerson
	BaseByGuestAmtTypePerRoom   = rateplans201810.BaseByGuestAmtTypePerRoom

	MealPlanCodeAllInclusive    = rateplans201810.MealPlanCodeAllInclusive
	MealPlanCodeBedAndBreakfast = rateplans201810.MealPlanCodeBedAndBreakfast
	MealPlanCodeFullBoard       = rateplans201810.MealPlanCodeFullBoard
	MealPlanCodeHalfBoard       = rateplans201810.MealPlanCodeHalfBoard
	MealPlanCodeRoomOnly        = rateplans201810.MealPlanCodeRoomOnly

	InvTypeExtra           = rateplans201810.InvTypeExtra
	InvTypeAlpineBitsExtra = rateplans201810.InvTypeAlpineBitsExtra

	ChargeTypeCodeDaily             = rateplans201810.ChargeTypeCodeDaily
	ChargeTypeCodePerStay           = rateplans201810.ChargeTypeCodePerStay
	ChargeTypeCodePerRoomPerStay    = rateplans201810.ChargeTypeCodePerRoomPerStay
	ChargeTypeCodePerRoomPerNight   = rateplans201810.ChargeTypeCodePerRoomPerNight
	ChargeTypeCodePerPersonPerStay  = rateplans201810.ChargeTypeCodePerPersonPerStay
	ChargeTypeCodePerPersonPerNight = rateplans201810.ChargeTypeCodePerPersonPerNight
	ChargeTypeCodeItem              = rateplans201810.ChargeTypeCodeItem

	PrerequisiteInvTypeAlpineBitsDOW = rateplans201810.PrerequisiteInvTypeAlpineBitsDOW
	PrerequisiteInvTypeRoomType      = rateplans201810.PrerequisiteInvTypeRoomType

	AgeQualifyingCodeChild = rateplans201810.AgeQualifyingCodeChild
	AgeQualifyingCodeAdult = rateplans201810.AgeQualifyingCodeAdult

	DescriptionNameTitle       = rateplans201810.DescriptionNameTitle
	DescriptionNameIntro       = rateplans201810.DescriptionNameIntro
	DescriptionNameDescription = rateplans201810.DescriptionNameDescription
	DescriptionNameGallery     = rateplans201810.DescriptionNameGallery
	DescriptionNameCodelist    = rateplans201810.DescriptionNameCodelist
)
