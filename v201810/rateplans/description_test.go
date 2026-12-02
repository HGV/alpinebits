package rateplans

import (
	"encoding/xml"
	"reflect"
	"strings"
	"testing"

	"github.com/HGV/alpinebits"
)

// gallery is the gallery of the spec's example (§4.5) with a second image.
const gallery = `<Description Name="gallery">` +
	`<Image>http://www.example.com/my-beautiful-room.jpg</Image>` +
	`<Text TextFormat="PlainText" Language="en">Beautiful room</Text>` +
	`<Text TextFormat="PlainText" Language="de">Schönes Zimmer</Text>` +
	`<Text TextFormat="PlainText">(C) 2012 Example Inc.</Text>` +
	`<URL>http://www.example.com/attribution/</URL>` +
	`<Image>http://www.example.com/my-other-room.jpg</Image>` +
	`<Text TextFormat="PlainText" Language="en">Other room</Text>` +
	`<Text TextFormat="PlainText">(C) 2020 Other Inc.</Text>` +
	`</Description>`

func plain(language, value string) alpinebits.Text {
	return alpinebits.Text{TextFormat: alpinebits.TextFormatPlainText, Language: language, Value: value}
}

func TestDescriptionGallery(t *testing.T) {
	// The descriptions around the gallery are decoded too.
	var plan RatePlan
	if err := xml.Unmarshal([]byte(`<RatePlan RatePlanCode="HB">`+
		`<Description Name="title"><Text TextFormat="PlainText" Language="en">Half board</Text></Description>`+
		gallery+
		`<Description Name="codelist"><ListItem>1</ListItem></Description>`+
		`</RatePlan>`), &plan); err != nil {
		t.Fatal(err)
	}
	want := []Description{
		{Name: DescriptionNameTitle, Texts: []alpinebits.Text{plain("en", "Half board")}},
		{Name: DescriptionNameGallery, Images: []Image{
			{
				URL:   "http://www.example.com/my-beautiful-room.jpg",
				Texts: []alpinebits.Text{plain("en", "Beautiful room"), plain("de", "Schönes Zimmer"), plain("", "(C) 2012 Example Inc.")},
				Links: []string{"http://www.example.com/attribution/"},
			},
			{
				URL:   "http://www.example.com/my-other-room.jpg",
				Texts: []alpinebits.Text{plain("en", "Other room"), plain("", "(C) 2020 Other Inc.")},
			},
		}},
		{Name: DescriptionNameCodelist, ListItems: []string{"1"}},
	}
	if !reflect.DeepEqual(plan.Descriptions, want) {
		t.Errorf("decoded %+v\nwant %+v", plan.Descriptions, want)
	}

	// Each image is encoded with its texts and links.
	b, err := xml.Marshal(want[1])
	if err != nil {
		t.Fatal(err)
	}
	if got := string(b); got != gallery {
		t.Errorf("encoded %s\nwant    %s", got, gallery)
	}
}

func TestDescriptionBeforeFirstImage(t *testing.T) {
	var d Description
	src := `<Description Name="gallery"><Text TextFormat="PlainText">orphan</Text><URL>http://example.com/</URL>` +
		`<Image>http://example.com/a.jpg</Image></Description>`
	if err := xml.NewDecoder(strings.NewReader(src)).Decode(&d); err != nil {
		t.Fatal(err)
	}
	want := Description{
		Name:   DescriptionNameGallery,
		Texts:  []alpinebits.Text{plain("", "orphan")},
		URLs:   []string{"http://example.com/"},
		Images: []Image{{URL: "http://example.com/a.jpg"}},
	}
	if !reflect.DeepEqual(d, want) {
		t.Errorf("decoded %+v\nwant %+v", d, want)
	}
}
