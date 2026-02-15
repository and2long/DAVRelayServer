package davxml

import (
	"encoding/xml"
	"io"
)

type MultiStatus struct {
	XMLName   xml.Name        `xml:"D:multistatus"`
	XmlnsD    string          `xml:"xmlns:D,attr"`
	Responses []ResponseEntry `xml:"D:response"`
}

type ResponseEntry struct {
	Href     string        `xml:"D:href"`
	Propstat PropstatEntry `xml:"D:propstat"`
}

type PropstatEntry struct {
	Prop   PropEntry `xml:"D:prop"`
	Status string    `xml:"D:status"`
}

type PropEntry struct {
	DisplayName      string       `xml:"D:displayname"`
	GetLastModified  string       `xml:"D:getlastmodified"`
	GetContentLength int64        `xml:"D:getcontentlength"`
	ResourceType     ResourceType `xml:"D:resourcetype"`
}

type ResourceType struct {
	Collection *struct{} `xml:"D:collection,omitempty"`
}

func WriteMultiStatus(w io.Writer, responses []ResponseEntry) error {
	ms := MultiStatus{
		XmlnsD:    "DAV:",
		Responses: responses,
	}
	if _, err := io.WriteString(w, xml.Header); err != nil {
		return err
	}
	enc := xml.NewEncoder(w)
	enc.Indent("", "  ")
	if err := enc.Encode(ms); err != nil {
		return err
	}
	return enc.Flush()
}
