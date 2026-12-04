// Package rateplans holds the AlpineBits 2024-10 RatePlans messages
// (OTA_HotelRatePlanNotif, §4.4). Their structure is unchanged from 2022-10, so
// the types are aliases; RatePlanNotifType Full replaces New.
package rateplans

import rateplans202210 "github.com/HGV/alpinebits/v202210/rateplans"

type (
	HotelRatePlanNotifRQ  = rateplans202210.HotelRatePlanNotifRQ
	HotelRatePlanNotifRS  = rateplans202210.HotelRatePlanNotifRS
	UniqueIDType          = rateplans202210.UniqueIDType
	Instance              = rateplans202210.Instance
	UniqueID              = rateplans202210.UniqueID
	RatePlans             = rateplans202210.RatePlans
	RatePlanNotifType     = rateplans202210.RatePlanNotifType
	RatePlanType          = rateplans202210.RatePlanType
	RatePlan              = rateplans202210.RatePlan
	Brackets              = rateplans202210.Brackets
	CodeContext           = rateplans202210.CodeContext
	BookingRule           = rateplans202210.BookingRule
	TimeUnit              = rateplans202210.TimeUnit
	MinMaxMessageType     = rateplans202210.MinMaxMessageType
	LengthOfStay          = rateplans202210.LengthOfStay
	DOWRestrictions       = rateplans202210.DOWRestrictions
	DaysOfWeek            = rateplans202210.DaysOfWeek
	Status                = rateplans202210.Status
	Restriction           = rateplans202210.Restriction
	RestrictionStatus     = rateplans202210.RestrictionStatus
	Rate                  = rateplans202210.Rate
	BaseByGuestAmtType    = rateplans202210.BaseByGuestAmtType
	BaseByGuestAmt        = rateplans202210.BaseByGuestAmt
	AdditionalGuestAmount = rateplans202210.AdditionalGuestAmount
	MealPlanCode          = rateplans202210.MealPlanCode
	MealsIncluded         = rateplans202210.MealsIncluded
	InvType               = rateplans202210.InvType
	ChargeTypeCode        = rateplans202210.ChargeTypeCode
	Supplement            = rateplans202210.Supplement
	PrerequisiteInvType   = rateplans202210.PrerequisiteInvType
	PrerequisiteInventory = rateplans202210.PrerequisiteInventory
	Offer                 = rateplans202210.Offer
	OfferRules            = rateplans202210.OfferRules
	OfferRule             = rateplans202210.OfferRule
	AgeQualifyingCode     = rateplans202210.AgeQualifyingCode
	Occupancy             = rateplans202210.Occupancy
	Guest                 = rateplans202210.Guest
	Discount              = rateplans202210.Discount
	DescriptionName       = rateplans202210.DescriptionName
	Description           = rateplans202210.Description
	Image                 = rateplans202210.Image
	Category              = rateplans202210.Category
	HotelInventory        = rateplans202210.HotelInventory
)

const (
	UniqueIDTypeReference = rateplans202210.UniqueIDTypeReference
	InstanceCompleteSet   = rateplans202210.InstanceCompleteSet

	RatePlanNotifTypeOverlay = rateplans202210.RatePlanNotifTypeOverlay
	RatePlanNotifTypeNew     = rateplans202210.RatePlanNotifTypeNew
	RatePlanNotifTypeRemove  = rateplans202210.RatePlanNotifTypeRemove

	RatePlanTypePromotional = rateplans202210.RatePlanTypePromotional
	CodeContextRoomType     = rateplans202210.CodeContextRoomType
	TimeUnitDay             = rateplans202210.TimeUnitDay

	MinMaxMessageTypeSetMinLOS         = rateplans202210.MinMaxMessageTypeSetMinLOS
	MinMaxMessageTypeSetForwardMinStay = rateplans202210.MinMaxMessageTypeSetForwardMinStay
	MinMaxMessageTypeSetMaxLOS         = rateplans202210.MinMaxMessageTypeSetMaxLOS
	MinMaxMessageTypeSetForwardMaxStay = rateplans202210.MinMaxMessageTypeSetForwardMaxStay

	StatusOpen        = rateplans202210.StatusOpen
	StatusClose       = rateplans202210.StatusClose
	RestrictionMaster = rateplans202210.RestrictionMaster

	BaseByGuestAmtTypePerPerson = rateplans202210.BaseByGuestAmtTypePerPerson
	BaseByGuestAmtTypePerRoom   = rateplans202210.BaseByGuestAmtTypePerRoom

	MealPlanCodeAllInclusive    = rateplans202210.MealPlanCodeAllInclusive
	MealPlanCodeBedAndBreakfast = rateplans202210.MealPlanCodeBedAndBreakfast
	MealPlanCodeFullBoard       = rateplans202210.MealPlanCodeFullBoard
	MealPlanCodeHalfBoard       = rateplans202210.MealPlanCodeHalfBoard
	MealPlanCodeRoomOnly        = rateplans202210.MealPlanCodeRoomOnly

	InvTypeExtra           = rateplans202210.InvTypeExtra
	InvTypeAlpineBitsExtra = rateplans202210.InvTypeAlpineBitsExtra

	ChargeTypeCodeDaily             = rateplans202210.ChargeTypeCodeDaily
	ChargeTypeCodePerRoomPerStay    = rateplans202210.ChargeTypeCodePerRoomPerStay
	ChargeTypeCodePerRoomPerNight   = rateplans202210.ChargeTypeCodePerRoomPerNight
	ChargeTypeCodePerPersonPerStay  = rateplans202210.ChargeTypeCodePerPersonPerStay
	ChargeTypeCodePerPersonPerNight = rateplans202210.ChargeTypeCodePerPersonPerNight
	ChargeTypeCodeItem              = rateplans202210.ChargeTypeCodeItem

	PrerequisiteInvTypeAlpineBitsDOW = rateplans202210.PrerequisiteInvTypeAlpineBitsDOW
	PrerequisiteInvTypeRoomType      = rateplans202210.PrerequisiteInvTypeRoomType

	AgeQualifyingCodeChild = rateplans202210.AgeQualifyingCodeChild
	AgeQualifyingCodeAdult = rateplans202210.AgeQualifyingCodeAdult

	DescriptionNameTitle       = rateplans202210.DescriptionNameTitle
	DescriptionNameIntro       = rateplans202210.DescriptionNameIntro
	DescriptionNameDescription = rateplans202210.DescriptionNameDescription
	DescriptionNameGallery     = rateplans202210.DescriptionNameGallery
	DescriptionNameCodelist    = rateplans202210.DescriptionNameCodelist

	// RatePlanNotifTypeFull sends a whole rate plan, in place of New.
	RatePlanNotifTypeFull RatePlanNotifType = "Full"
)
