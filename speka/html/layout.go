package html

import "github.com/egorbanin/speka/speka"

type layout struct {
	Name     string
	Desc     string
	Menu     menu
	Services []serviceView
	Methods  []methodView
}

type serviceView struct {
	Prefix string
	Href   string
}

type methodView struct {
	ID       string
	Name     string
	Desc     string
	Params   []*speka.Property
	Response []*speka.Property
	Errors   []string
}
