package rateplans

import (
	"encoding/xml"

	"github.com/HGV/alpinebits"
)

// Description is a text of a rate plan, supplement or offer. Its Name says
// which elements it holds: Texts for title, intro and description, ListItems
// for codelist and Images for gallery.
//
// A gallery is a sequence of images, each an Image element followed by its
// Text and URL elements (§4.5). As encoding/xml cannot keep elements of
// different names in order, Description decodes and encodes itself.
type Description struct {
	Name      DescriptionName
	ListItems []string
	// Texts and URLs are the elements before the first Image.
	Texts  []alpinebits.Text
	URLs   []string
	Images []Image
}

// Image is an image of a gallery with the elements that follow it.
type Image struct {
	URL string
	// Texts describe the image, at most one per Language, and give its
	// copyright notice, in the one Text without Language.
	Texts []alpinebits.Text
	// Links are the URL elements, linking to the image's attribution. The
	// spec allows one.
	Links []string
}

func (d *Description) UnmarshalXML(dec *xml.Decoder, start xml.StartElement) error {
	*d = Description{}
	for _, a := range start.Attr {
		if a.Name.Local == "Name" {
			d.Name = DescriptionName(a.Value)
		}
	}
	for {
		tok, err := dec.Token()
		if err != nil {
			return err
		}
		switch t := tok.(type) {
		case xml.StartElement:
			if err := d.decodeElement(dec, t); err != nil {
				return err
			}
		case xml.EndElement:
			return nil
		}
	}
}

// decodeElement adds the element starting with start to d: a Text or URL to
// the Image before it, if any.
func (d *Description) decodeElement(dec *xml.Decoder, start xml.StartElement) error {
	var image *Image
	if n := len(d.Images); n > 0 {
		image = &d.Images[n-1]
	}
	switch start.Name.Local {
	case "ListItem":
		var item string
		if err := dec.DecodeElement(&item, &start); err != nil {
			return err
		}
		d.ListItems = append(d.ListItems, item)
	case "Image":
		var url string
		if err := dec.DecodeElement(&url, &start); err != nil {
			return err
		}
		d.Images = append(d.Images, Image{URL: url})
	case "Text":
		var text alpinebits.Text
		if err := dec.DecodeElement(&text, &start); err != nil {
			return err
		}
		if image != nil {
			image.Texts = append(image.Texts, text)
		} else {
			d.Texts = append(d.Texts, text)
		}
	case "URL":
		var url string
		if err := dec.DecodeElement(&url, &start); err != nil {
			return err
		}
		if image != nil {
			image.Links = append(image.Links, url)
		} else {
			d.URLs = append(d.URLs, url)
		}
	default:
		return dec.Skip()
	}
	return nil
}

func (d Description) MarshalXML(enc *xml.Encoder, start xml.StartElement) error {
	start.Attr = append(start.Attr, xml.Attr{Name: xml.Name{Local: "Name"}, Value: string(d.Name)})
	if err := enc.EncodeToken(start); err != nil {
		return err
	}
	var err error
	encode := func(name string, v any) {
		if err == nil {
			err = enc.EncodeElement(v, xml.StartElement{Name: xml.Name{Local: name}})
		}
	}
	for _, item := range d.ListItems {
		encode("ListItem", item)
	}
	for _, text := range d.Texts {
		encode("Text", text)
	}
	for _, url := range d.URLs {
		encode("URL", url)
	}
	for _, image := range d.Images {
		encode("Image", image.URL)
		for _, text := range image.Texts {
			encode("Text", text)
		}
		for _, link := range image.Links {
			encode("URL", link)
		}
	}
	if err != nil {
		return err
	}
	return enc.EncodeToken(start.End())
}
