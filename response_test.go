package alpinebits

import (
	"encoding/xml"
	"errors"
	"reflect"
	"testing"
)

func TestRequestCompleteSet(t *testing.T) {
	b, err := xml.Marshal(OK(RequestCompleteSetWarning(StatusSendRatePlans)))
	if err != nil {
		t.Fatal(err)
	}
	want := `<Response Version="1.0"><Success></Success><Warnings><Warning Type="11" Status="ALPINEBITS_SEND_RATEPLANS"></Warning></Warnings></Response>`
	if string(b) != want {
		t.Errorf("OK = %s, want %s", b, want)
	}

	var rs Response
	rs.setErrors(Errors{{Type: ErrTypeApplicationError, Message: "unknown room"}, RequestCompleteSet(StatusSendInventory)})
	if !rs.RequestsCompleteSet(StatusSendInventory) || rs.RequestsCompleteSet(StatusSendFreeRooms) {
		t.Error("RequestsCompleteSet does not find the requested status in errors")
	}
	if !OK(RequestCompleteSetWarning(StatusSendFreeRooms)).RequestsCompleteSet(StatusSendFreeRooms) {
		t.Error("RequestsCompleteSet does not find the requested status in warnings")
	}
}

func TestResponseErr(t *testing.T) {
	if err := OK().Err(); err != nil {
		t.Errorf("OK().Err() = %v, want nil", err)
	}

	errs := Errors{{Type: ErrTypeApplicationError, Message: "unknown room"}}
	var rs Response
	rs.setErrors(errs)
	rej, ok := errors.AsType[*Rejection](rs.Err())
	if !ok {
		t.Fatalf("Err() = %v, want *Rejection", rs.Err())
	}
	if !reflect.DeepEqual(rej.Errors, errs) {
		t.Errorf("Rejection.Errors = %v, want %v", rej.Errors, errs)
	}
}
